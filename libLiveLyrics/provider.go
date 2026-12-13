package libLiveLyrics

import (
	"context"
	"errors"
	"fmt"

	"github.com/Nadim147c/go-mpris"
	"github.com/Nadim147c/waybar-lyric/internal/lyric/models"
	internalProvider "github.com/Nadim147c/waybar-lyric/internal/lyric/provider"
	"github.com/Nadim147c/waybar-lyric/internal/player"
)

// Provider fetches synchronized lyrics for a track. Implementations should
// honor ctx cancellation and may be called concurrently.
type Provider interface {
	Name() string
	Fetch(ctx context.Context, track Metadata) (Lyrics, error)
}

// MinimumScore is the minimum match score used by the built-in providers.
const MinimumScore = internalProvider.MinimumScore

// Score calculates how well a search result matches track metadata.
func Score(track Metadata, result LyricsResult) float64 {
	internalTrack := &player.Metadata{
		Player: track.Player, ID: track.ID, Artist: track.Artist,
		Artists: append([]string(nil), track.Artists...), Title: track.Title,
		RawArtist: track.RawArtist, RawTitle: track.RawTitle, Album: track.Album,
		Length: track.Length, Position: track.Position, Volume: track.Volume,
		Shuffle: track.Shuffle, Status: playerStatus(track.Status),
	}
	return internalProvider.Score(internalTrack, internalProvider.LyricsResult{
		Title: result.Title, Artist: result.Artist, Album: result.Album, Duration: result.Duration,
	})
}

// NewProvider creates a Provider from a name and fetch function.
func NewProvider(name string, fetch func(context.Context, Metadata) (Lyrics, error)) Provider {
	return ProviderFunc{ProviderName: name, FetchFunc: fetch}
}

// WordLevelSyncScore reports the fraction of lines that have word-level timing.
func WordLevelSyncScore(lines []Line) float64 {
	internalLines := make(models.Lines, len(lines))
	for i, line := range lines {
		words := make([]models.Word, len(line.Words))
		for j, word := range line.Words {
			words[j] = models.Word{Start: word.Start, End: word.End, Text: word.Text}
		}
		internalLines[i] = models.Line{Timestamp: line.Timestamp, Text: line.Text, Words: words}
	}
	return internalProvider.WordLevelSyncScore(internalLines)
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

func adaptProviders(providers []Provider) ([]*internalProvider.LyricProvider, error) {
	adapted := make([]*internalProvider.LyricProvider, 0, len(providers))
	for _, p := range providers {
		if p == nil {
			return nil, errors.New("provider is nil")
		}
		name := p.Name()
		if name == "" {
			return nil, errors.New("provider name is empty")
		}
		adapted = append(adapted, internalProvider.NewProvider(name, func(ctx context.Context, track *player.Metadata) (models.Lyrics, error) {
			result, err := p.Fetch(ctx, fromInternalMetadata(track))
			if err != nil {
				return models.Lyrics{}, err
			}
			return toInternalLyrics(result)
		}))
	}
	return adapted, nil
}

func playerStatus(status string) mpris.PlaybackStatus {
	return mpris.PlaybackStatus(status)
}

func toInternalMetadata(metadata Metadata) (*player.Metadata, error) {
	var trackURL *player.URL
	if metadata.URL != "" {
		parsed, err := player.NewURL(metadata.URL)
		if err != nil {
			return nil, fmt.Errorf("invalid track URL: %w", err)
		}
		trackURL = parsed
	}
	return &player.Metadata{
		Player: metadata.Player, ID: metadata.ID, Artist: metadata.Artist,
		Artists: append([]string(nil), metadata.Artists...), Title: metadata.Title,
		RawArtist: metadata.RawArtist, RawTitle: metadata.RawTitle, Album: metadata.Album,
		Cover: metadata.Cover, URL: trackURL, Volume: metadata.Volume,
		Position: metadata.Position, Length: metadata.Length, Shuffle: metadata.Shuffle,
		Status: playerStatus(metadata.Status),
	}, nil
}

func fromInternalMetadata(metadata *player.Metadata) Metadata {
	if metadata == nil {
		return Metadata{}
	}
	var url string
	if metadata.URL != nil {
		url = metadata.URL.String()
	}
	return Metadata{
		Player: metadata.Player, ID: metadata.ID, Artist: metadata.Artist,
		Artists: append([]string(nil), metadata.Artists...), Title: metadata.Title,
		RawArtist: metadata.RawArtist, RawTitle: metadata.RawTitle, Album: metadata.Album,
		Cover: metadata.Cover, URL: url, Volume: metadata.Volume,
		Position: metadata.Position, Length: metadata.Length, Shuffle: metadata.Shuffle,
		Status: string(metadata.Status),
	}
}

func toInternalLyrics(lyrics Lyrics) (models.Lyrics, error) {
	var metadata *player.Metadata
	if lyrics.Metadata != nil {
		var err error
		metadata, err = toInternalMetadata(*lyrics.Metadata)
		if err != nil {
			return models.Lyrics{}, err
		}
	}
	lines := make(models.Lines, len(lyrics.Lines))
	for i, line := range lyrics.Lines {
		words := make([]models.Word, len(line.Words))
		for j, word := range line.Words {
			words[j] = models.Word{Start: word.Start, End: word.End, Text: word.Text}
		}
		lines[i] = models.Line{Timestamp: line.Timestamp, Text: line.Text, Words: words}
	}
	return models.Lyrics{Metadata: metadata, LastUpdate: lyrics.LastUpdate, Lines: lines, Score: lyrics.Score}, nil
}

func fromInternalLyrics(lyrics models.Lyrics) Lyrics {
	var metadata *Metadata
	if lyrics.Metadata != nil {
		converted := fromInternalMetadata(lyrics.Metadata)
		metadata = &converted
	}
	lines := make([]Line, len(lyrics.Lines))
	for i, line := range lyrics.Lines {
		words := make([]Word, len(line.Words))
		for j, word := range line.Words {
			words[j] = Word{Start: word.Start, End: word.End, Text: word.Text}
		}
		lines[i] = Line{Timestamp: line.Timestamp, Text: line.Text, Words: words}
	}
	return Lyrics{Metadata: metadata, LastUpdate: lyrics.LastUpdate, Lines: lines, Score: lyrics.Score}
}
