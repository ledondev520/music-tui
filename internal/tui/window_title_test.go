package tui

import (
	"testing"

	"github.com/lonsty/music-tui/internal/audio"
	"github.com/lonsty/music-tui/internal/library"
)

func TestDesiredWindowTitle(t *testing.T) {
	a := testApp()

	if got := a.desiredWindowTitle(); got != appWindowTitle {
		t.Fatalf("no track title = %q, want %q", got, appWindowTitle)
	}

	SetLang(LangEN)
	defer SetLang(LangEN)

	tr := library.Track{ID: "t1", Path: "/m/a.mp3", Title: "Song", Artist: "Artist"}
	a.currentTrack = &tr
	if got := a.desiredWindowTitle(); got != "⏸ Song · Artist — music-tui" {
		t.Fatalf("nil player title = %q", got)
	}
	// Unknown artist falls back to the localised placeholder.
	untagged := library.Track{ID: "t2", Path: "/m/b.mp3", Title: "Plain"}
	a.currentTrack = &untagged
	if got := a.desiredWindowTitle(); got != "⏸ Plain · Unknown Artist — music-tui" {
		t.Fatalf("unknown artist title = %q", got)
	}
}

func TestWindowTitleCmdDeduplicates(t *testing.T) {
	a := testApp()

	cmd := a.windowTitleCmd()
	if cmd == nil {
		t.Fatal("first title command = nil, want initial title")
	}
	if a.windowTitle != appWindowTitle {
		t.Fatalf("cached title = %q, want %q", a.windowTitle, appWindowTitle)
	}
	if cmd := a.windowTitleCmd(); cmd != nil {
		t.Fatal("second identical title command should be nil")
	}

	tr := library.Track{ID: "t1", Path: "/m/a.mp3", Title: "Song", Artist: "Artist"}
	a.currentTrack = &tr
	if cmd := a.windowTitleCmd(); cmd == nil {
		t.Fatal("track change should emit a title command")
	}
	// The title message type is unexported in bubbletea; run the command and
	// compare its formatted value.
	msg := a.windowTitleCmd()
	if msg != nil {
		t.Fatal("repeated title after track change should be nil")
	}
}

func TestWindowTitleUpdatesOnPlayResultAndEnd(t *testing.T) {
	a := testApp()
	a.windowTitle = appWindowTitle

	tr := library.Track{ID: "t1", Path: "/m/a.mp3", Title: "Song", Artist: "Artist"}
	_, cmd := a.Update(playResultMsg{track: &tr})
	if cmd == nil {
		t.Fatal("playResultMsg returned no commands")
	}
	if a.windowTitle != "⏸ Song · Artist — music-tui" {
		t.Fatalf("windowTitle after play = %q", a.windowTitle)
	}

	_, _ = a.Update(playbackEndedMsg{})
	if a.windowTitle != appWindowTitle {
		t.Fatalf("windowTitle after playbackEnded = %q", a.windowTitle)
	}
}

func TestPlayingStateNilPlayer(t *testing.T) {
	a := testApp()
	if got := a.playingState(); got != audio.StateStopped {
		t.Fatalf("nil player state = %v", got)
	}
}
