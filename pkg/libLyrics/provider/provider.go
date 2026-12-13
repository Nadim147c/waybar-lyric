package provider

import (
	"context"
	"sync"
	"time"

	"github.com/Nadim147c/waybar-lyric/internal/match"
	"github.com/Nadim147c/waybar-lyric/pkg/libLyrics/models"
)

// Result is the lyrics result.
type Result struct {
	Lyrics   models.Lyrics
	Source   string
	Provider Provider
	Err      error
}

// FetchFunc fetches lyrics from a lyrics source.
type FetchFuncResult func(ctx context.Context, metadata models.Metadata) (models.Lyrics, error)

// FetchFunc fetches lyrics from a lyrics source.
type FetchFunc func(ctx context.Context, wg *sync.WaitGroup, metadata models.Metadata, out chan<- Result)

type Provider interface {
	Is(p Provider) bool
	String() string
	Fetch(ctx context.Context, wg *sync.WaitGroup, metadata models.Metadata, out chan<- Result)
}

// ProviderFunc creates a new LyricProvider.
func ProviderFunc(id string, f FetchFuncResult) Provider {
	return &providerFunc{id, f}
}

type providerFunc struct {
	id      string
	fetcher FetchFuncResult
}

func (p *providerFunc) Is(target Provider) bool {
	pf, ok := target.(*providerFunc)
	if !ok {
		return false
	}
	return p.id == pf.id
}

func (p *providerFunc) String() string { return p.id }

func (p *providerFunc) Fetch(ctx context.Context, wg *sync.WaitGroup, metadata models.Metadata, out chan<- Result) {
	var res Result
	res.Provider = p
	res.Source = p.id
	res.Lyrics, res.Err = p.fetcher(ctx, metadata)
	out <- res
	wg.Done()
}

// WordLevelSyncScore returns score of lines sync.
func WordLevelSyncScore(lines models.Lines) float64 {
	size := len(lines)
	var count int
	for _, line := range lines {
		if len(line.Words) != 0 {
			count++
		}
	}
	return float64(count) / float64(size)
}

// MinimumScore is the minimum score required to consider the downloaded lyrics
// as the lyrics of the current song!
const MinimumScore float64 = 3.5

// LyricsResult represents the metadata returned from a lyrics provider.
type LyricsResult struct {
	Title    string
	Artist   string
	Album    string
	Duration time.Duration
}

// Score calculates a similarity score between an MPRIS track and a LyricsResult
// to determine if the lyrics are suitable for the current track. Returns true
// is lyrics is suitable.
func Score(track, result models.Metadata) float64 {
	titleScore := match.Strings(track.Title, result.Title) * 2
	durationScore := match.Durations(track.Length, result.Length) * 2
	artistsScore := match.Strings(track.Artist, result.Artist)
	albumScore := match.Strings(track.Album, result.Album)
	return durationScore + titleScore + albumScore + artistsScore
}
