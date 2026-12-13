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
