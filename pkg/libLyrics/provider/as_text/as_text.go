package asText

import (
	"context"

	"github.com/Nadim147c/go-mpris"
	"github.com/Nadim147c/waybar-lyric/internal/player"
	"github.com/Nadim147c/waybar-lyric/pkg/libLyrics/formats/lrc"
	"github.com/Nadim147c/waybar-lyric/pkg/libLyrics/models"
	"github.com/Nadim147c/waybar-lyric/pkg/libLyrics/provider"
	"github.com/spf13/cast"
)

// Provider is a lyrics provider that gets lyrics from touan's asText metadata.
var Provider = provider.ProviderFunc("asText metadata parser",
	func(ctx context.Context, metadata models.Metadata) (models.Lyrics, error) {
		playerMetadata, ok := ctx.Value(player.MetadataContextKey).(*player.Metadata)
		if !ok {
			return models.Lyrics{}, models.ErrLyricsNotFound
		}

		asText, err := playerMetadata.Metadata.Get(mpris.KeyAsText)
		if err != nil {
			return models.Lyrics{}, err
		}

		text, err := cast.ToStringE(asText)
		if err != nil {
			return models.Lyrics{}, err
		}

		lines, err := lrc.ParseText(text)
		if err != nil {
			return models.Lyrics{}, err
		}

		const score = 1.0

		return models.Lyrics{Lines: lines, Score: score}, nil //nolint
	})
