// Package ttml parses timed-text markup lyrics.
package ttml

import (
	"io"
	"time"

	internal "github.com/Nadim147c/waybar-lyric/internal/lyric/formats/ttml"
	"github.com/Nadim147c/waybar-lyric/libLiveLyrics"
	"github.com/Nadim147c/waybar-lyric/libLiveLyrics/formats/internal/convert"
)

var ErrBodyNotFound = internal.ErrBodyNotFound

func Parse(r io.Reader) ([]libLiveLyrics.Line, error) {
	lines, err := internal.Parse(r)
	return convert.FromInternal(lines), convert.Error(err)
}

func ParseText(text string) ([]libLiveLyrics.Line, error) {
	lines, err := internal.ParseText(text)
	return convert.FromInternal(lines), convert.Error(err)
}

func GetLength(r io.Reader) (time.Duration, error) { return internal.GetLength(r) }

func GetTextLength(text string) (time.Duration, error) { return internal.GetTextLength(text) }
