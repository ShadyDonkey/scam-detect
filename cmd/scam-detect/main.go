package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ShadyDonkey/scam-detect/internal/bot"
	"github.com/ShadyDonkey/scam-detect/internal/config"
	"github.com/ShadyDonkey/scam-detect/internal/database"
)

const shutdownTimeout = 10 * time.Second

func main() {
	slog.SetDefault(
		slog.New(
			slog.NewTextHandler(
				os.Stdout, &slog.HandlerOptions{
					Level: slog.LevelDebug, // TODO: change this to level and have it change on config load?
				},
			),
		),
	)

	if err := run(); err != nil {
		slog.Error("Fatal error occurred", slog.Any("err", err))
		os.Exit(1)
	}
}

func run() error {
	configPath := flag.String("config", "config.toml", "Path to TOML config file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	slog.Debug("Loaded config", "config", cfg)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.New(ctx, cfg.Database)
	if err != nil {
		return fmt.Errorf("create database: %w", err)
	}
	defer closeWithTimeout("database", db.Close)

	b, err := bot.New(ctx, cfg.Discord)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to create bot", "error", err)
		os.Exit(1)
	}
	defer closeWithTimeout("bot", b.Close)

	if err = b.Open(ctx); err != nil {
		slog.ErrorContext(ctx, "Failed to open bot", "error", err)
		os.Exit(1)
	}

	slog.InfoContext(ctx, "Bot started")
	<-ctx.Done()
	slog.Info("Shutting down")

	return nil
}

func closeWithTimeout(name string, close func(ctx context.Context) error) {
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := close(ctx); err != nil {
		slog.Error("error during shutdown", slog.String("component", name), slog.Any("err", err))
	}
}
