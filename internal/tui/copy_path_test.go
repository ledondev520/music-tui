package tui

import (
	"bytes"
	"encoding/base64"
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
)

func decodeOSC52(out string) (string, bool) {
	const prefix = "\x1b]52;c;"
	i := strings.Index(out, prefix)
	if i < 0 {
		return "", false
	}
	rest := out[i+len(prefix):]
	j := strings.IndexByte(rest, 0x07)
	if j < 0 {
		return "", false
	}
	raw, err := base64.StdEncoding.DecodeString(rest[:j])
	if err != nil {
		return "", false
	}
	return string(raw), true
}

func TestOSC52Sequence(t *testing.T) {
	seq := osc52Sequence("/music/a b.mp3")
	if !strings.HasPrefix(seq, "\x1b]52;c;") || !strings.HasSuffix(seq, "\x07") {
		t.Fatalf("sequence = %q", seq)
	}
	if got, ok := decodeOSC52(seq); !ok || got != "/music/a b.mp3" {
		t.Fatalf("decoded = %q ok=%v", got, ok)
	}
}

func TestCopyPathLocalTrackList(t *testing.T) {
	SetLang(LangEN)
	a := testApp(
		library.Track{ID: "a", Path: "/music/one.mp3", Title: "One"},
		library.Track{ID: "b", Path: "/music/two.mp3", Title: "Two"},
	)
	var buf bytes.Buffer
	a.clipboardOut = &buf
	a.cursorPos = 1
	cmd := a.handleKey(runeMsg("y"))
	if cmd != nil {
		_ = cmd()
	}
	if got, ok := decodeOSC52(buf.String()); !ok || got != "/music/two.mp3" {
		t.Fatalf("clipboard = %q ok=%v (buf=%q)", got, ok, buf.String())
	}
	if a.statusMsg != "Copied path: /music/two.mp3" {
		t.Fatalf("status = %q", a.statusMsg)
	}
	if a.statusMsgExpiry.IsZero() {
		t.Fatal("status expiry not set")
	}
}

func TestCopyPathGroupAndOverlays(t *testing.T) {
	SetLang(LangEN)
	a := testApp(
		library.Track{ID: "a", Path: "/music/one.mp3", Title: "One", Artist: "X", Album: "Al"},
		library.Track{ID: "b", Path: "/music/two.mp3", Title: "Two", Artist: "X", Album: "Al"},
	)
	a.st = nil
	a.view = libraryViewAlbums
	a.rebuildGroups()
	var buf bytes.Buffer
	a.clipboardOut = &buf
	a.handleGroupKey(runeMsg("y"))
	if got, _ := decodeOSC52(buf.String()); got != "/music/one.mp3" {
		t.Fatalf("group copy = %q (buf=%q)", got, buf.String())
	}
	// Queue overlay copies the cursor row.
	buf.Reset()
	a.view = libraryViewTracks
	a.activeOvl = overlayQueue
	a.ids = []string{"a", "b"}
	a.cursor = 1
	a.handleQueueKey(runeMsg("y"))
	if got, _ := decodeOSC52(buf.String()); got != "/music/two.mp3" {
		t.Fatalf("queue copy = %q (buf=%q)", got, buf.String())
	}
	// Recent overlay copies the cursor row.
	buf.Reset()
	a.activeOvl = overlayRecent
	a.recentTracks = []library.Track{a.tracks[0]}
	a.recentCursor = 0
	a.handleRecentKey(runeMsg("y"))
	if got, _ := decodeOSC52(buf.String()); got != "/music/one.mp3" {
		t.Fatalf("recent copy = %q (buf=%q)", got, buf.String())
	}
	// Playlist list keeps y as duplicate.
	a.activeOvl = overlayNone
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	if got, ok := registry.Resolve([]Scope{scopePlaylistList, scopeGlobal}, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}}, a); !ok || got != actionPlaylistDuplicate {
		t.Fatalf("playlist list y resolved to %q ok=%v", got, ok)
	}
}

func TestCopyPathNoTargetAndError(t *testing.T) {
	SetLang(LangEN)
	a := testApp()
	var buf bytes.Buffer
	a.clipboardOut = &buf
	a.handleKey(runeMsg("y"))
	if buf.Len() != 0 {
		t.Fatalf("empty list wrote %q", buf.String())
	}
	if a.statusMsg != "No track to copy" {
		t.Fatalf("status = %q", a.statusMsg)
	}
	// Falls back to the playing track when the list is empty.
	a.currentTrack = &library.Track{ID: "p", Path: "/music/playing.mp3", Title: "Playing"}
	a.handleKey(runeMsg("y"))
	if got, _ := decodeOSC52(buf.String()); got != "/music/playing.mp3" {
		t.Fatalf("playing fallback = %q", got)
	}
	// Writer error reports the localized error.
	a.clipboardOut = errWriter{}
	a.handleKey(runeMsg("y"))
	if a.statusMsg != "Could not copy path" {
		t.Fatalf("error status = %q", a.statusMsg)
	}
}

type errWriter struct{}

func (errWriter) Write([]byte) (int, error) { return 0, errors.New("boom") }
