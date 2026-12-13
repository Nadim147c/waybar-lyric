package libLiveLyrics

import (
	"context"
	"errors"
	"strings"

	"github.com/Nadim147c/waybar-lyric/internal/match"
)

// Provider fetches synchronized lyrics for a track. Implementations should
// honor ctx cancellation and may be called concurrently.
type Provider interface {
	Name() string
	Fetch(ctx context.Context, track Metadata) (Lyrics, error)
}

// MinimumScore is the minimum match score used by the built-in providers.
const MinimumScore = 3.5

// Score calculates how well a search result matches track metadata.
func Score(track Metadata, result LyricsResult) float64 {
	durationScore := match.Durations(track.Length, result.Duration) * 2
	titleScore := match.Strings(track.RawTitle, result.Title) * 2
	var artistsScore float64
	if len(track.Artists) > 1 {
		var separate float64
		for _, artist := range track.Artists {
			separate += match.Strings(artist, result.Artist)
		}
		joined := match.Strings(strings.Join(track.Artists, ", "), result.Artist)
		artistsScore = max(separate, joined)
	} else {
		artistsScore = match.Strings(track.RawArtist, result.Artist)
	}
	albumScore := match.Strings(track.Album, result.Album)
	return durationScore + titleScore + albumScore + artistsScore
}

// NewProvider creates a Provider from a name and fetch function.
func NewProvider(name string, fetch func(context.Context, Metadata) (Lyrics, error)) Provider {
	return ProviderFunc{ProviderName: name, FetchFunc: fetch}
}

// WordLevelSyncScore reports the fraction of lines that have word-level timing.
func WordLevelSyncScore(lines []Line) float64 {
	if len(lines) == 0 {
		return 0
	}
	var count int
	for _, line := range lines {
		if len(line.Words) > 0 {
			count++
		}
	}
	return float64(count) / float64(len(lines))
}

// ProviderFunc adapts a function to the Provider interface.
type ProviderFunc struct {
	ProviderName string
	FetchFunc    func(context.Context, Metadata) (Lyrics, error)
}

func (p ProviderFunc) Name() string { return p.ProviderName }

func (p ProviderFunc) Fetch(ctx context.Context, track Metadata) (Lyrics, error) {
	if p.FetchFunc == nil {
		return Lyrics{}, errors.New("provider fetch function is nil")
	}
	return p.FetchFunc(ctx, track)
}
