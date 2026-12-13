package lyric

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"os"
	"regexp"
	"slices"
	"sync"
	"time"

	"github.com/Nadim147c/waybar-lyric/internal/config"
	"github.com/Nadim147c/waybar-lyric/internal/lyric/models"
	"github.com/Nadim147c/waybar-lyric/internal/lyric/provider"
	asText "github.com/Nadim147c/waybar-lyric/internal/lyric/provider/as_text"
	"github.com/Nadim147c/waybar-lyric/internal/lyric/provider/betterlyrics"
	"github.com/Nadim147c/waybar-lyric/internal/lyric/provider/embedded"
	lrcFile "github.com/Nadim147c/waybar-lyric/internal/lyric/provider/lrc_file"
	"github.com/Nadim147c/waybar-lyric/internal/lyric/provider/lrclib"
	"github.com/Nadim147c/waybar-lyric/internal/lyric/provider/netease"
	"github.com/Nadim147c/waybar-lyric/internal/lyric/provider/simpmusic"
	"github.com/Nadim147c/waybar-lyric/internal/lyric/provider/youlyplus"
	"github.com/Nadim147c/waybar-lyric/internal/player"
	"github.com/Nadim147c/waybar-lyric/internal/str"
	"github.com/gofrs/flock"
)

const flockPathPrefix = "/tmp/waybar-lyric"

// lyricTimeout is the timeout duration for lyrics download.
// TODO: add cli flag for user defined duration.
const lyricTimeout = 20 * time.Second

var cacheProvider = provider.NewProvider("cache",
	func(ctx context.Context, metadata *player.Metadata) (models.Lyrics, error) {
		return Store.Load(metadata.ID, true)
	})

var providers = []*provider.LyricProvider{
	cacheProvider,
	asText.Provider,
	lrcFile.Provider,
	embedded.Provider,
	youlyplus.Provider,
	betterlyrics.Provider,
	simpmusic.Provider,
	lrclib.Provider,
	netease.Provider,
}

var reArtists = regexp.MustCompile(`(, | and )`)

const MinimumUpgradeInterval = 30 * time.Hour

// GetLyrics returns lyrics for given *player.Info.
func GetLyrics(ctx context.Context, metadata *player.Metadata) (models.Lyrics, error) {
	return GetLyricsWithProviders(ctx, metadata, nil)
}

// GetLyricsWithProviders returns lyrics using the built-in providers and any
// additional providers supplied by the caller.
func GetLyricsWithProviders(ctx context.Context, metadata *player.Metadata, additional []*provider.LyricProvider) (models.Lyrics, error) {
	uri := metadata.ID
	lyrics, err := Store.Load(uri, true)
	if err == nil && lyrics.Score > 1 ||
		time.Since(lyrics.LastUpdate) < MinimumUpgradeInterval {
		return lyrics, nil
	}

	// we try to upgrade

	lockCtx, cancel := context.WithTimeout(ctx, lyricTimeout)
	defer cancel()

	lockFile := fmt.Sprintf("%s-%s.lock", flockPathPrefix, metadata.ID)
	flocker := flock.New(lockFile)
	locked, err := flocker.TryLockContext(lockCtx, 200*time.Millisecond)
	if err != nil {
		Store.NotFound(metadata.ID)
		return models.Lyrics{}, fmt.Errorf("failed to take flock for id(%s): %v", metadata.ID, err)
	}
	defer os.Remove(lockFile)
	defer flocker.Close()

	if !locked {
		return models.Lyrics{}, fmt.Errorf("another instance is trying to download: id(%s)", metadata.ID)
	}

	if metadata.URL != nil {
		metadata.RawArtist = reArtists.ReplaceAllLiteralString(metadata.RawArtist, ", ")
	}

	var wg sync.WaitGroup

	ctx, cancel = context.WithTimeout(ctx, lyricTimeout)
	defer cancel()

	out := make(chan provider.Result, 10)
	allProviders := make([]*provider.LyricProvider, 0, len(providers)+len(additional))
	allProviders = append(allProviders, providers...)
	allProviders = append(allProviders, additional...)
	for _, p := range allProviders {
		wg.Add(1)
		go p.Fetch(ctx, &wg, metadata, out)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	var errs []error
	var results []provider.Result

	for res := range out {
		if res.Err != nil {
			errs = append(errs, res.Err)
			continue
		}
		if res.Lyrics.Score > 0.5 {
			results = append(results, res)
		}
	}

	if len(results) == 0 {
		Store.NotFound(metadata.ID)
		return models.Lyrics{}, errors.Join(errs...)
	}

	errs = slices.DeleteFunc(errs, func(e error) bool {
		return errors.Is(e, context.Canceled)
	})

	err = errors.Join(errs...)
	if err != nil {
		slog.Info("One or more provider failed (it is normal)", "error", err)
	}

	var best provider.Result
	score := math.Inf(-1)

	filtered := filterOutliers(results, 0.7)

	for _, result := range filtered {
		lyricsScore := provider.WordLevelSyncScore(result.Lyrics.Lines)
		currentScore := result.Lyrics.Score + lyricsScore
		if currentScore > score {
			best = result
			score = currentScore
		}
	}

	best.Lyrics.Score = score

	slog.Info("lyrics found", "provider", best.Provider, "word-sync", best.Lyrics.Score > 1)

	lyrics = best.Lyrics
	lyrics.Metadata = metadata
	lyrics.LastUpdate = time.Now()

	slices.SortFunc(lyrics.Lines, func(a, b models.Line) int {
		return int((a.Timestamp - b.Timestamp) / time.Millisecond)
	})

	if err := Store.Save(lyrics); err != nil {
		return lyrics, fmt.Errorf("failed to save lyrics cache json: %w", err)
	}

	CensorLyrics(lyrics)
	TruncateLyrics(lyrics)
	return lyrics, nil
}

// CensorLyrics censors the lyrics with given filtering type.
func CensorLyrics(lyrics models.Lyrics) {
	if !config.FilterProfanity {
		return
	}

	for i, line := range lyrics.Lines {
		lyrics.Lines[i].Text = str.CensorText(line.Text)
		if len(lyrics.Lines[i].Words) == 0 {
			continue
		}
		for j, word := range lyrics.Lines[i].Words {
			lyrics.Lines[i].Words[j].Text = str.CensorText(word.Text)
		}
	}
}

// TruncateLyrics truncates all lines using utf8 character length from user
// input.
func TruncateLyrics(lyrics models.Lyrics) {
	for i, l := range lyrics.Lines {
		lyrics.Lines[i].Text = str.Truncate(l.Text)
	}
}
