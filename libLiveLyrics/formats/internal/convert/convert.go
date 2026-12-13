package convert

import (
	"github.com/Nadim147c/waybar-lyric/internal/lyric/models"
	"github.com/Nadim147c/waybar-lyric/libLiveLyrics"
)

func FromInternal(lines models.Lines) []libLiveLyrics.Line {
	out := make([]libLiveLyrics.Line, len(lines))
	for i, line := range lines {
		words := make([]libLiveLyrics.Word, len(line.Words))
		for j, word := range line.Words {
			words[j] = libLiveLyrics.Word{Start: word.Start, End: word.End, Text: word.Text}
		}
		out[i] = libLiveLyrics.Line{Timestamp: line.Timestamp, Text: line.Text, Words: words}
	}
	return out
}

func ToInternal(lines []libLiveLyrics.Line) models.Lines {
	out := make(models.Lines, len(lines))
	for i, line := range lines {
		words := make([]models.Word, len(line.Words))
		for j, word := range line.Words {
			words[j] = models.Word{Start: word.Start, End: word.End, Text: word.Text}
		}
		out[i] = models.Line{Timestamp: line.Timestamp, Text: line.Text, Words: words}
	}
	return out
}
