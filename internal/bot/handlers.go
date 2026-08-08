package bot

import (
	"log/slog"

	"github.com/disgoorg/disgo/events"
)

func (b *Bot) onMessageCreate(e *events.MessageCreate) {
	if e.Message.Author.Bot {
		return
	}

	slog.InfoContext(b.ctx, "%s : %s", e.Message.Author.Username, e.Message.Content)
}
