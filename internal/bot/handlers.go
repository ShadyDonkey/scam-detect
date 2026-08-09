package bot

import (
	"context"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/MatthewSH/pdq"
	_ "golang.org/x/image/webp"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
)

const attachmentFetchTimeout = 10 * time.Second
const attachmentMaxBytes = 10 << 20

func (b *Bot) onMessageCreate(e *events.MessageCreate) {
	if e.Message.Author.Bot {
		return
	}

	slog.InfoContext(b.ctx, fmt.Sprintf("%s : %s", e.Message.Author.Username, e.Message.Content))
}

func hashAttachment(ctx context.Context, att discord.Attachment) (*pdq.Hash256, error) {
	fetchCtx, cancel := context.WithTimeout(ctx, attachmentFetchTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(fetchCtx, http.MethodGet, att.URL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch attachment: %w", err)
	}

	defer func(Body io.ReadCloser) {
		err = Body.Close()
		if err != nil {
			slog.ErrorContext(fetchCtx, "failed to close attachment body", "err", err)
		}
	}(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch attachment: %s", resp.Status)
	}

	limited := io.LimitReader(resp.Body, attachmentMaxBytes+1)
	img, _, err := image.Decode(limited)
	if err != nil {
		return nil, fmt.Errorf("failed to decode attachment: %w", err)
	}

	result, err := pdq.Hash(img)
	if err != nil {
		return nil, fmt.Errorf("failed to hash attachment: %w", err)
	}

	return &result.Hash, nil
}

func isImageAttachment(att discord.Attachment) bool {
	ct := *att.ContentType

	return ct != "" && (ct == "image/png" || ct == "image/jpeg" || ct == "image/webp")
}
