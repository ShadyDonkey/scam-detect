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
	if e.Message.Author.ID == e.Client().ApplicationID {
		return
	}

	/*
		TODO List:
		- attachments
		- embeds
		- forwards
	*/

	for _, att := range e.Message.Attachments {
		if !isImageAttachment(att) {
			continue
		}

		result, err := hashAttachment(b.ctx, att)
		if err != nil {
			slog.ErrorContext(
				b.ctx, "bot: failed to hash attachment",
				slog.String("filename", att.Filename),
				slog.String("channel_id", e.ChannelID.String()),
				slog.Any("err", err),
			)

			continue
		}

		if result.Quality < pdq.DefaultQualityThreshold {
			slog.DebugContext(
				b.ctx, "bot: skipping low-quality attachment hash",
				slog.String("filename", att.Filename),
				slog.Int("quality", result.Quality),
			)

			continue
		}

		match, ok := b.detector.Match(result.Hash)
		if !ok {
			continue
		}

		// TODO: this.
		slog.WarnContext(
			b.ctx, "bot: scam image match",
			slog.String("filename", att.Filename),
			slog.String("channel_id", e.ChannelID.String()),
			slog.String("message_id", e.MessageID.String()),
			slog.String("author_id", e.Message.Author.ID.String()),
			slog.Int("distance", match.Distance),
			slog.String("matched_hash", match.Hash.String()),
		)
	}

}

func hashAttachment(ctx context.Context, att discord.Attachment) (*pdq.Result, error) {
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

	return &result, nil
}

func isImageAttachment(att discord.Attachment) bool {
	if att.ContentType == nil {
		return false
	}

	ct := *att.ContentType

	return ct != "" && (ct == "image/png" || ct == "image/jpeg" || ct == "image/webp")
}
