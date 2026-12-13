//go:build linux

package libLiveLyrics

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Nadim147c/waybar-lyric/internal/lyric"
	internalProvider "github.com/Nadim147c/waybar-lyric/internal/lyric/provider"
)

// Options controls current-line rendering and custom providers.
type Options struct {
	Providers      []Provider
	Detailed       bool
	LyricOnly      bool
	NoTooltip      bool
	TooltipLines   int
	TooltipColor   string
	BreakTooltip   int
	MaxTextLength  int
	UpdateInterval time.Duration
	PlayerList     []string
}

// Client fetches lyrics, renders current-line results, and monitors MPRIS on
// Linux.
type Client struct {
	providers []*internalProvider.LyricProvider
	options   Options
}

// NewClient creates a Linux MPRIS client with the supplied custom providers.
func NewClient(options Options) (*Client, error) {
	providers, err := adaptProviders(options.Providers)
	if err != nil {
		return nil, err
	}
	if options.TooltipLines <= 0 {
		options.TooltipLines = 8
	} else if options.TooltipLines < 4 {
		options.TooltipLines = 4
	}
	if options.TooltipColor == "" {
		options.TooltipColor = "#cccccc"
	}
	if options.BreakTooltip <= 0 {
		options.BreakTooltip = 100000
	}
	if options.MaxTextLength <= 0 {
		options.MaxTextLength = 150
	}
	if options.UpdateInterval <= 0 {
		options.UpdateInterval = time.Second / 15
	}
	options.PlayerList = append([]string(nil), options.PlayerList...)
	return &Client{providers: providers, options: options}, nil
}

// FetchLyrics returns the complete synchronized lyrics for track.
func (c *Client) FetchLyrics(ctx context.Context, track Metadata) (Lyrics, error) {
	if c == nil {
		return Lyrics{}, errors.New("client is nil")
	}
	internalTrack, err := toInternalMetadata(track)
	if err != nil {
		return Lyrics{}, err
	}
	if internalTrack.ID == "" {
		return Lyrics{}, errors.New("track ID is empty")
	}
	internalLyrics, err := lyric.GetLyricsWithProviders(ctx, internalTrack, c.providers)
	return fromInternalLyrics(internalLyrics), publicError(err)
}

// Current returns a structured representation of the current Waybar lyric.
// The supplied track position is used to select and highlight the active line.
func (c *Client) Current(ctx context.Context, track Metadata) (LiveLyrics, error) {
	lyrics, err := c.FetchLyrics(ctx, track)
	if err != nil {
		return LiveLyrics{}, err
	}
	return c.Render(track, lyrics), nil
}

// Render creates the current structured output from a track and fetched lyrics.
func (c *Client) Render(track Metadata, lyrics Lyrics) LiveLyrics {
	if c == nil {
		c = &Client{options: Options{TooltipLines: 8, TooltipColor: "#cccccc", BreakTooltip: 100000, MaxTextLength: 150}}
	}
	if len(lyrics.Lines) == 0 {
		output := playerOutput(track, c.options)
		output.Alt = "no_lyric"
		return output
	}
	index := 0
	for i := range lyrics.Lines {
		if track.Position <= lyrics.Lines[i].Timestamp {
			break
		}
		index = i
	}
	line := lyrics.Lines[index]

	output := LiveLyrics{
		ID: track.ID, Player: track.Player, Alt: "lyric",
		Class: []string{"lyric", "playing"}, Percentage: percentage(track),
		Text:    renderLineText(line, track.Position, c.options.MaxTextLength),
		Tooltip: renderTooltip(lyrics.Lines, index, c.options),
	}
	if line.Text == "" && len(line.Words) == 0 {
		output.Text = truncate(fmt.Sprintf("%s - %s", track.Artist, track.Title), c.options.MaxTextLength)
		output.Alt = "music"
		output.Class = []string{"music", "playing"}
	}
	if track.Status == "Paused" {
		output.Alt = "paused"
		output.Class = []string{"paused"}
		if !c.options.LyricOnly {
			output.Text = fmt.Sprintf("%s - %s", track.Artist, track.Title)
		}
	}
	if c.options.Detailed {
		copy := track
		output.Info = &copy
		output.Lines = lyrics.Lines
	}
	return output
}

func playerOutput(track Metadata, options Options) LiveLyrics {
	text := ""
	if !options.LyricOnly {
		text = fmt.Sprintf("%s - %s", track.Artist, track.Title)
	}
	status := "playing"
	if track.Status == "Paused" {
		status = "paused"
	}
	output := LiveLyrics{
		ID: track.ID, Player: track.Player, Text: text,
		Class: []string{status}, Alt: status, Percentage: percentage(track),
	}
	if options.Detailed {
		copy := track
		output.Info = &copy
	}
	return output
}

func percentage(track Metadata) int {
	if track.Length == 0 {
		return 0
	}
	return int(track.Position * 100 / track.Length)
}

func renderLineText(line Line, position time.Duration, limit int) string {
	if len(line.Words) == 0 {
		return truncate(line.Text, limit)
	}
	var out strings.Builder
	for _, word := range line.Words {
		if position < word.Start {
			out.WriteString(word.Text)
		} else {
			out.WriteString("<b>")
			out.WriteString(word.Text)
			out.WriteString("</b>")
		}
	}
	return out.String()
}

func renderTooltip(lines []Line, index int, options Options) string {
	if options.NoTooltip {
		return ""
	}
	start := max(index-2, 0)
	end := min(max(index+options.TooltipLines-2, start+1), len(lines))
	var out strings.Builder
	fmt.Fprintf(&out, "<span foreground=%q>", options.TooltipColor)
	last := end - start - 1
	for i, line := range lines[start:end] {
		text := line.Text
		if text == "" {
			text = "󰝚 "
		} else {
			text = breakLine(text, options.BreakTooltip)
		}
		if start+i == index {
			fmt.Fprintf(&out, "</span><b><big>%s</big></b>\n<span foreground=%q>", text, options.TooltipColor)
			continue
		}
		if i != last {
			out.WriteString(text)
			out.WriteByte('\n')
		}
	}
	out.WriteString("</span>")
	return out.String()
}

func breakLine(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	words := strings.Fields(text)
	var out strings.Builder
	lineLen := 0
	for _, word := range words {
		if lineLen == 0 {
			out.WriteString(word)
			lineLen = len(word)
		} else if lineLen+len(word) < limit {
			out.WriteByte(' ')
			out.WriteString(word)
			lineLen += len(word) + 1
		} else {
			out.WriteByte('\n')
			out.WriteString(word)
			lineLen = len(word)
		}
	}
	return out.String()
}

func truncate(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	if limit > 3 {
		return string(runes[:limit-3]) + "..."
	}
	return string(runes[:limit])
}
