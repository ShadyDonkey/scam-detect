package bot

import (
	"context"
	"log/slog"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/handler"
)

var commands = []discord.ApplicationCommandCreate{
	discord.SlashCommandCreate{
		Name:        "ping",
		Description: "Pong!",
	},
	discord.SlashCommandCreate{
		Name:                     "admin",
		Description:              "Admin commands",
		DefaultMemberPermissions: ,
		Options:                  nil,
	},
}

func registerCommands(ctx context.Context, mux *handler.Mux) {
	mux.SlashCommand("/ping", handlePing)

	mux.Error(
		func(e *handler.InteractionEvent, err error) {
			slog.ErrorContext(ctx, "bot: interaction handler error", slog.Any("err", err))
		},
	)
}

func handlePing(_ discord.SlashCommandInteractionData, e *handler.CommandEvent) error {
	return e.CreateMessage(
		discord.MessageCreate{
			Content: "pong",
			Flags:   discord.MessageFlagEphemeral,
		},
	)
}
