package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/ShadyDonkey/scam-detect/internal/bot"
	"github.com/ShadyDonkey/scam-detect/internal/config"
	"github.com/ShadyDonkey/scam-detect/internal/database"
)

func main() {
	configPath := flag.String("config", "config.toml", "Path to TOML config file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		slog.Error("Failed to load config", "error", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	slog.SetDefault(
		slog.New(
			slog.NewTextHandler(
				os.Stdout, &slog.HandlerOptions{
					Level: slog.LevelDebug,
				},
			),
		),
	)

	slog.InfoContext(ctx, "Loaded config", "config", cfg)

	db, err := database.New(ctx, cfg.Database)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to create database", "error", err)
		os.Exit(1)
	}

	b, err := bot.New(ctx, cfg.Discord)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to create bot", "error", err)
		os.Exit(1)
	}

	if err = b.Open(ctx); err != nil {
		slog.ErrorContext(ctx, "Failed to open bot", "error", err)
		os.Exit(1)
	}

	slog.InfoContext(ctx, "Bot started")

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM, syscall.SIGINT, syscall.SIGQUIT)

	<-shutdown
	slog.Info("Shutting down")

	db.Close(ctx)
	b.Close(ctx)
}
