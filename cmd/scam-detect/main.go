package main

import (
	"flag"
	"log/slog"
	"os"

	"github.com/ShadyDonkey/scam-detect/internal/config"
)

func main() {
	configPath := flag.String("config", "config.toml", "Path to TOML config file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		panic(err)
	}

	logger := slog.New(
		slog.NewTextHandler(
			os.Stdout, &slog.HandlerOptions{
				Level: slog.LevelDebug,
			},
		),
	)

	logger.Info("Loaded config", "config", cfg)
}
