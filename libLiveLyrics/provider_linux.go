//go:build linux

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
		Status: mpris.PlaybackStatus(metadata.Status),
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

func publicError(err error) error {
	if errors.Is(err, models.ErrLyricsNotFound) {
		return wrappedError{sentinel: ErrLyricsNotFound, cause: err}
	}
	if errors.Is(err, models.ErrLyricsNotSynced) {
		return wrappedError{sentinel: ErrLyricsNotSynced, cause: err}
	}
	if errors.Is(err, models.ErrSearchResultEmpty) {
		return wrappedError{sentinel: ErrSearchResultEmpty, cause: err}
	}
	var scoreErr *models.LyricsMatchScoreError
	if errors.As(err, &scoreErr) {
		return &LyricsMatchScoreError{
			Score: scoreErr.Score, Threshold: scoreErr.Threshold, cause: err,
		}
	}
	return err
}
