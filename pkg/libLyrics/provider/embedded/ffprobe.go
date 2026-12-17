package embedded

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"os/exec"

	"github.com/Nadim147c/waybar-lyric/internal/player"
	"github.com/Nadim147c/waybar-lyric/pkg/libLyrics/formats/lrc"
	"github.com/Nadim147c/waybar-lyric/pkg/libLyrics/models"
	"github.com/Nadim147c/waybar-lyric/pkg/libLyrics/provider"
)

type ffprobeOutput struct {
	Streams []streams `json:"streams"`
}
type streams struct {
	Tags map[string]string `json:"tags"`
}

// Provider is a lyrics provider that gets lyrics from `LYRICS` tags of local
// file.
var Provider = provider.ProviderFunc("embedded lyrics in audio file",
	func(ctx context.Context, metadata models.Metadata) (models.Lyrics, error) {
		playerMetadata, ok := ctx.Value(player.MetadataContextKey).(*player.Metadata)
		if !ok {
			return models.Lyrics{}, models.ErrLyricsNotFound
		}

		if playerMetadata.URL.Scheme != "file" {
			return models.Lyrics{}, models.ErrLyricsNotFound
		}

		ffprobe, err := exec.LookPath("ffprobe")
		if err != nil {
			return models.Lyrics{}, err
		}

		path := playerMetadata.URL.Path
		output, err := exec.CommandContext(
			ctx, ffprobe,
			"-v", "quiet",
			"-show_streams",
			"-print_format", "json",
			path,
		).Output()
		if err != nil {
			return models.Lyrics{}, err
		}

		var result ffprobeOutput
		err = json.Unmarshal(output, &result)
		if err != nil {
			return models.Lyrics{}, err
		}

		tags := map[string]string{}
		for _, stream := range result.Streams {
			maps.Copy(tags, stream.Tags)
		}

		errs := []error{models.ErrLyricsNotFound}

		keys := []string{"LYRICS", "SYLT", "USLT", "lyrics", "lyrics-eng"}
		for _, key := range keys {
			value, ok := tags[key]
			if !ok || value == "" {
				continue
			}
			lines, err := lrc.ParseText(value)
			if err != nil {
				errs = append(errs, err)
				continue
			}

			const score = 1.0
			return models.Lyrics{Lines: lines, Score: score}, nil //nolint
		}

		return models.Lyrics{}, errors.Join(errs...)
	})
