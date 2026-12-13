// Package lyricsfile parses the YAML synchronized lyric format.
package lyricsfile

import (
	"io"

	internal "github.com/Nadim147c/waybar-lyric/internal/lyric/formats/lyricsfile"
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
