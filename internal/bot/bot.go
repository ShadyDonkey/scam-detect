package bot

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/ShadyDonkey/scam-detect/internal/config"
	"github.com/ShadyDonkey/scam-detect/internal/detector"
	"github.com/disgoorg/disgo"
	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/gateway"
	"github.com/disgoorg/disgo/handler"
	"github.com/disgoorg/snowflake/v2"
)

type Bot struct {
	ctx      context.Context
	client   *bot.Client
	guildID  snowflake.ID
	detector *detector.Detector
}

func New(ctx context.Context, detector *detector.Detector, cfg config.DiscordConfig) (*Bot, error) {
	guildID, err := snowflake.Parse(cfg.GuildID)
	if err != nil {
		return nil, fmt.Errorf("bot: failed to parse guild ID: %w", err)
	}

	mux := handler.New()
	mux.DefaultContext(ctx)
	registerCommands(ctx, mux)

	b := &Bot{
		ctx:      ctx,
		guildID:  guildID,
		detector: detector,
	}

	client, err := disgo.New(
		cfg.Token,
		bot.WithLogger(
			slog.New(
				slog.NewTextHandler(
					os.Stdout, &slog.HandlerOptions{
						Level: slog.LevelInfo,
					},
				),
			),
		),
		bot.WithGatewayConfigOpts(
			gateway.WithIntents(
				gateway.IntentGuildMessages,
				gateway.IntentMessageContent,
			),
		),
		bot.WithEventManagerConfigOpts(
			bot.WithAsyncEventsEnabled(),
		),
		bot.WithEventListeners(mux),
		bot.WithEventListenerFunc(b.onMessageCreate),
	)
	if err != nil {
		return nil, fmt.Errorf("bot: failed to create disgo client: %w", err)
	}

	b.client = client

	return b, nil
}

func (b *Bot) Open(ctx context.Context) error {
	// TODO: only do this if needed
	// if err := handler.SyncCommands(b.client, commands, []snowflake.ID{b.guildID}); err != nil {
	// 	return fmt.Errorf("bot: failed to sync commands: %w", err)
	// }

	if err := b.client.OpenGateway(ctx); err != nil {
		return fmt.Errorf("bot: failed to open gateway: %w", err)
	}

	slog.InfoContext(ctx, "bot: connected to gateway")

	return nil
}

func (b *Bot) Close(ctx context.Context) error {
	b.client.Close(ctx)

	return nil
}
