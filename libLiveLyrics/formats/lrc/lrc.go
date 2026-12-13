// Package lrc parses and renders synchronized LRC lyrics.
package lrc

import (
	"io"

	internal "github.com/Nadim147c/waybar-lyric/internal/lyric/formats/lrc"
	"github.com/Nadim147c/waybar-lyric/internal/lyric/models"
	"github.com/Nadim147c/waybar-lyric/internal/player"
	"github.com/Nadim147c/waybar-lyric/libLiveLyrics"
	"github.com/Nadim147c/waybar-lyric/libLiveLyrics/formats/internal/convert"
)

func Parse(r io.Reader) ([]libLiveLyrics.Line, error) {
	lines, err := internal.Parse(r)
	return convert.FromInternal(lines), convert.Error(err)
}

func ParseText(text string) ([]libLiveLyrics.Line, error) {
	lines, err := internal.ParseText(text)
	return convert.FromInternal(lines), convert.Error(err)
}

func Render(lyrics libLiveLyrics.Lyrics) []byte {
	result := models.Lyrics{Lines: convert.ToInternal(lyrics.Lines)}
	if lyrics.Metadata != nil {
		result.Metadata = &player.Metadata{
			Title:  lyrics.Metadata.Title,
			Artist: lyrics.Metadata.Artist,
			Album:  lyrics.Metadata.Album,
		}
	}
	return internal.Render(result)
}
