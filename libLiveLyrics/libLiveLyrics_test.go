//go:build linux

package libLiveLyrics

import (
	"testing"
	"time"
)

func TestRenderDetailedCurrentLyric(t *testing.T) {
	client, err := NewClient(Options{Detailed: true, NoTooltip: true})
	if err != nil {
		t.Fatal(err)
	}
	track := Metadata{ID: "id", Player: "player", Position: 1500 * time.Millisecond, Length: 3 * time.Second}
	lyrics := Lyrics{Lines: []Line{
		{Timestamp: 0, Text: "hello", Words: []Word{{Start: 0, End: time.Second, Text: "hello"}}},
		{Timestamp: time.Second, Text: "world", Words: []Word{{Start: time.Second, End: 2 * time.Second, Text: "world"}}},
	}}

	got := client.Render(track, lyrics)
	if got.Text != "<b>world</b>" || got.ID != "id" || got.Percentage != 50 {
		t.Fatalf("unexpected current line output: %#v", got)
	}
	if len(got.Lines) != 2 || got.Info == nil || got.Info.ID != track.ID {
		t.Fatalf("detailed output missing structured track/lyrics: %#v", got)
	}
}

func TestConvertWaybarLyric(t *testing.T) {
	type appLyric struct {
		Text string `json:"text"`
		Alt  string `json:"alt"`
	}
	got, err := Convert[appLyric](LiveLyrics{Text: "line", Alt: "lyric"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Text != "line" || got.Alt != "lyric" {
		t.Fatalf("unexpected converted result: %#v", got)
	}
}

func TestNewClientRejectsNilProvider(t *testing.T) {
	if _, err := NewClient(Options{Providers: []Provider{nil}}); err == nil {
		t.Fatal("NewClient accepted nil provider")
	}
}

func TestSendLatestReplacesQueuedUpdate(t *testing.T) {
	updates := make(chan LiveLyrics, 1)
	updates <- LiveLyrics{Text: "old"}

	if !sendLatest(t.Context(), updates, LiveLyrics{Text: "new"}) {
		t.Fatal("sendLatest reported cancellation")
	}
	if got := <-updates; got.Text != "new" {
		t.Fatalf("queued update = %q, want newest update", got.Text)
	}
}

func TestSendLatestDoesNotBlockUnbufferedChannel(t *testing.T) {
	if sendLatest(t.Context(), make(chan LiveLyrics), LiveLyrics{Text: "dropped"}) {
		t.Fatal("sendLatest reported an update that was not queued")
	}
}

func TestLiveLyricsIsIgnoresPositionOnlyChanges(t *testing.T) {
	left := LiveLyrics{Text: "line", Alt: "lyric", Class: []string{"lyric", "playing"}, Info: &Metadata{Position: time.Second}}
	right := LiveLyrics{Text: "line", Alt: "lyric", Class: []string{"lyric", "playing"}, Info: &Metadata{Position: 2 * time.Second}}

	if !left.Is(&right, true) {
		t.Fatal("position-only change should not trigger a new Waybar output")
	}
}

func TestLiveLyricsIsZeroIncludesDetailedFields(t *testing.T) {
	if !(LiveLyrics{}).IsZero() {
		t.Fatal("empty result should be zero")
	}
	if (LiveLyrics{Info: &Metadata{}}).IsZero() {
		t.Fatal("detailed metadata should prevent a zero result")
	}
}
