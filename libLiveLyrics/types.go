// Package libLiveLyrics provides a public Go API for fetching and rendering
// synchronized lyrics with waybar-lyric.
package libLiveLyrics

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"
)

var (
	// ErrLyricsNotFound indicates that no lyrics could be found.
	ErrLyricsNotFound = errors.New("lyrics not found")
	// ErrLyricsNotSynced indicates that lyrics were found but have no timing.
	ErrLyricsNotSynced = errors.New("lyrics is not synced")
	// ErrSearchResultEmpty indicates that a provider returned no search results.
	ErrSearchResultEmpty = errors.New("search result is empty")
)

// LyricsMatchScoreError indicates that a lyric match did not meet its threshold.
type LyricsMatchScoreError struct {
	Score, Threshold float64
	cause            error
}

func (e *LyricsMatchScoreError) Error() string {
	return fmt.Sprintf("insufficient lyrics match score: %.2f < %.2f", e.Score, e.Threshold)
}

func (e *LyricsMatchScoreError) Unwrap() error { return e.cause }

// LyricsResult describes a candidate returned by a provider search.
type LyricsResult struct {
	Title    string
	Artist   string
	Album    string
	Duration time.Duration
}

// Metadata describes a track independently of any specific player integration.
type Metadata struct {
	Player    string        `json:"player"`
	ID        string        `json:"id"`
	Artist    string        `json:"artist"`
	Artists   []string      `json:"artists"`
	Title     string        `json:"title"`
	RawArtist string        `json:"raw_artist"`
	RawTitle  string        `json:"raw_title"`
	Album     string        `json:"album"`
	Cover     string        `json:"cover"`
	URL       string        `json:"url"`
	Volume    float64       `json:"volume"`
	Position  time.Duration `json:"position"`
	Length    time.Duration `json:"length"`
	Shuffle   bool          `json:"shuffle"`
	Status    string        `json:"status"`
}

// Word is a synchronized word. A start and end of -1 indicates a separator.
type Word struct {
	Start time.Duration `json:"start"`
	End   time.Duration `json:"end"`
	Text  string        `json:"word"`
}

// IsSeparator reports whether the word is an untimed separator.
func (w Word) IsSeparator() bool { return w.Start == -1 && w.End == -1 }

// Line is a synchronized line of lyrics.
type Line struct {
	Timestamp time.Duration `json:"time"`
	Text      string        `json:"line"`
	Words     []Word        `json:"words,omitempty"`
}

// Lyrics is a complete synchronized lyric result.
type Lyrics struct {
	Metadata   *Metadata `json:"metadata,omitempty"`
	LastUpdate time.Time `json:"last_update"`
	Lines      []Line    `json:"lyrics"`
	Score      float64   `json:"score"`
}

// LiveLyrics is the structured current-line output. Its JSON field names match
// the detailed Waybar output, but it can be used without JSON encoding.
type LiveLyrics struct {
	ID         string    `json:"id"`
	Player     string    `json:"player"`
	Text       string    `json:"text"`
	Class      []string  `json:"class,omitempty"`
	Alt        string    `json:"alt,omitempty"`
	Tooltip    string    `json:"tooltip,omitempty"`
	Percentage int       `json:"percentage"`
	Info       *Metadata `json:"info,omitempty"`
	Lines      []Line    `json:"lines,omitempty"`
}

// LiveLyric is an alias for LiveLyrics, suitable for channel element names.
type LiveLyric = LiveLyrics

// IsZero reports whether the value contains no output or detailed metadata.
func (w LiveLyrics) IsZero() bool {
	return w.ID == "" &&
		w.Player == "" &&
		w.Text == "" &&
		len(w.Class) == 0 &&
		w.Alt == "" &&
		w.Tooltip == "" &&
		w.Percentage == 0 &&
		w.Info == nil &&
		len(w.Lines) == 0
}

type wrappedError struct {
	sentinel error
	cause    error
}

func (e wrappedError) Error() string { return e.cause.Error() }

func (e wrappedError) Unwrap() []error { return []error{e.sentinel, e.cause} }

// WriteJSON encodes the Waybar-compatible representation without escaping
// markup characters, matching the executable's output format.
func (w LiveLyrics) WriteJSON(dst io.Writer) error {
	encoder := json.NewEncoder(dst)
	encoder.SetEscapeHTML(false)
	return encoder.Encode(w)
}

// Is reports whether the visible Waybar output and relevant detailed player
// state match another update.
func (w LiveLyrics) Is(other *LiveLyrics, detailed bool) bool {
	if other == nil ||
		w.Text != other.Text ||
		w.Alt != other.Alt ||
		w.Tooltip != other.Tooltip ||
		w.Percentage != other.Percentage ||
		len(w.Class) != len(other.Class) {
		return false
	}
	for i := range w.Class {
		if w.Class[i] != other.Class[i] {
			return false
		}
	}
	if !detailed {
		return true
	}
	if w.Info == nil || other.Info == nil {
		return w.Info == nil && other.Info == nil
	}
	return w.Info.Shuffle == other.Info.Shuffle &&
		w.Info.Status == other.Info.Status &&
		w.Info.Volume == other.Info.Volume
}

// Convert marshals src as JSON and decodes it into the caller's type. This
// supports adapting LiveLyrics and Lyrics to application-specific structs.
func Convert[T any](src any) (T, error) {
	var out T
	data, err := json.Marshal(src)
	if err != nil {
		return out, err
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return out, err
	}
	return out, nil
}

// Map converts a value to its JSON object representation.
func Map(value any) (map[string]any, error) {
	result, err := Convert[map[string]any](value)
	if err != nil {
		return nil, fmt.Errorf("convert value to map: %w", err)
	}
	if result == nil {
		return nil, errors.New("converted value is not a JSON object")
	}
	return result, nil
}
