package lrc

import (
	"testing"
	"time"
)

func TestParseTextReturnsPublicTypes(t *testing.T) {
	lines, err := ParseText("[00:01.00]hello")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 || lines[1].Timestamp != time.Second || lines[1].Text != "hello" {
		t.Fatalf("unexpected parsed lyrics: %#v", lines)
	}
}
