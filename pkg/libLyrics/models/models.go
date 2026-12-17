package models

import (
	"errors"
	"fmt"
	"time"

	"github.com/Nadim147c/waybar-lyric/internal/player"
)

var (
	// ErrLyricsNotFound indicates that the requested lyrics could not be found.
	ErrLyricsNotFound = errors.New("lyrics not found")
	// ErrLyricsNotFound indicates that the requested lyrics could not be found.
	ErrSearchResultEmpty = errors.New("search result is empty")
	// ErrLyricsNotSynced indicates that the lyrics are available but not
	// time-synchronized.
	ErrLyricsNotSynced = errors.New("lyrics is not synced")
)

// Line is a line of synchronized lyrics.
type Line struct {
	Timestamp time.Duration `json:"time"`
	Text      string        `json:"line"`
	Words     []Word        `json:"words,omitzero"`
}

type Word struct {
	Start time.Duration `json:"start"`
	End   time.Duration `json:"end"`
	Text  string        `json:"word"`
}

func (w Word) IsSeparator() bool { return w.Start == -1 && w.End == -1 }

// Lines is a slice of Line.
type Lines []Line

// Lyrics is the synchronized structured lyrics.
type Lyrics struct {
	Score      float64   `json:"score"`
	Lines      Lines     `json:"lyrics"`
	LastUpdate time.Time `json:"last_update"`
	Metadata   Metadata  `json:"metadata"`
}

// Metadata holds required information fetching lyrics.
type Metadata struct {
	Artist string        `json:"artist"`
	Title  string        `json:"title"`
	Album  string        `json:"album"`
	URL    string        `json:"url"`
	Length time.Duration `json:"length"`
}

func NewMetadata(pm *player.Metadata) Metadata {
	return Metadata{
		Artist: pm.RawArtist,
		Title:  pm.RawTitle,
		Album:  pm.Album,
		URL:    pm.URL.String(),
		Length: pm.Length,
	}
}

// LyricsMatchScoreError is error when lyrics response does not satisfies the
// minimum matching score required.
type LyricsMatchScoreError struct {
	Score, Threshold float64
}

func (e *LyricsMatchScoreError) Error() string {
	return fmt.Sprintf("insufficient lyrics match score: %.2f < %.2f", e.Score, e.Threshold)
}
