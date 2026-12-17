package lrcFile

import (
	"context"
	"os"
	"path/filepath"

	"github.com/Nadim147c/waybar-lyric/internal/player"
	"github.com/Nadim147c/waybar-lyric/pkg/libLyrics/formats/lrc"
	"github.com/Nadim147c/waybar-lyric/pkg/libLyrics/models"
	"github.com/Nadim147c/waybar-lyric/pkg/libLyrics/provider"
)

// Provider is a lyrics provider that gets lyrics from touan's asText metadata.
var Provider = provider.ProviderFunc("local .lrc file",
	func(ctx context.Context, metadata models.Metadata) (models.Lyrics, error) {
		playerMetadata, ok := ctx.Value(player.MetadataContextKey).(*player.Metadata)
		if !ok {
			return models.Lyrics{}, models.ErrLyricsNotFound
		}

		if playerMetadata.URL.Scheme != "file" {
			return models.Lyrics{}, models.ErrLyricsNotFound
		}

		path := playerMetadata.URL.Path
		ext := filepath.Ext(path)

		// lyrics file path
		lrcFile := path[:len(path)-len(ext)] + ".lrc"

		f, err := os.Open(lrcFile)
		if err != nil {
			return models.Lyrics{}, err
		}
		defer f.Close()

		lines, err := lrc.Parse(f)
		if err != nil {
			return models.Lyrics{}, err
		}

		const score = 1.0

		return models.Lyrics{Lines: lines, Score: score}, nil //nolint
	})
