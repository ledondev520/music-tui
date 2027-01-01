package tui

import (
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/lyrics"
	"github.com/lonsty/music-tui/internal/store"
)

func lyricsOffsetResetApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	st := openActionTestStore(t)
	tr := library.Track{ID: "t1", Path: "/m/a.mp3", Title: "Alpha"}
	if err := st.UpsertTrack(tr, 1); err != nil {
		t.Fatal(err)
	}
	a := testApp(tr)
	a.st = st
	a.currentTrack = &a.tracks[0]
	a.synced = true
	a.lines = []lyrics.Line{{Time: 1000 * time.Millisecond, Text: "one"}, {Time: 5000 * time.Millisecond, Text: "two"}}
	a.offset = 1500 * time.Millisecond
	if err := st.SetSetting(store.KeyLyricsOffsetPrefix+"t1", "1500"); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(store.KeyLyricsOffsetPrefix+"t2", "-500"); err != nil {
		t.Fatal(err)
	}
	return a, st
}

func TestResetLyricsOffsetClearsCurrentTrackOnly(t *testing.T) {
	SetLang(LangEN)
	a, st := lyricsOffsetResetApp(t)
	cmd := a.handleKey(runeMsg("Z"))
	if cmd != nil {
		_ = cmd()
	}
	if a.offset != 0 {
		t.Fatalf("offset = %v, want 0", a.offset)
	}
	if a.statusMsg != T("lyrics_offset_reset") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	got, err := st.GetSetting(store.KeyLyricsOffsetPrefix + "t1")
	if err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Fatalf("offset setting for t1 = %q, want deleted", got)
	}
	other, _ := st.GetSetting(store.KeyLyricsOffsetPrefix + "t2")
	if other != "-500" {
		t.Fatalf("other track offset = %q, want -500", other)
	}
}

func TestResetLyricsOffsetPlainLyricsAndNoTrack(t *testing.T) {
	SetLang(LangEN)
	a, st := lyricsOffsetResetApp(t)
	a.offset = 0
	a.synced = false
	a.lines = []lyrics.Line{{Text: "plain"}}
	a.handleKey(runeMsg("Z"))
	if a.statusMsg != T("lyrics_offset_synced_only") {
		t.Fatalf("plain status = %q", a.statusMsg)
	}
	if raw, _ := st.GetSetting(store.KeyLyricsOffsetPrefix + "t1"); raw != "1500" {
		t.Fatalf("plain reset changed setting: %q", raw)
	}
	// No current track: silent no-op.
	a.currentTrack = nil
	a.statusMsg = "keep"
	a.handleKey(runeMsg("Z"))
	if a.statusMsg != "keep" {
		t.Fatalf("no-track status = %q", a.statusMsg)
	}
}

func TestResetLyricsOffsetInFullscreenScope(t *testing.T) {
	SetLang(LangEN)
	a, _ := lyricsOffsetResetApp(t)
	got, ok := registry.Resolve([]Scope{scopeFullscreen, scopeGlobal}, runeMsg("Z"), a)
	if !ok || got != actionResetLyricsOffset {
		t.Fatalf("fullscreen Z resolved to %q ok=%v", got, ok)
	}
	got, ok = registry.Resolve([]Scope{scopeLocalTracks, scopeTracklist, scopeGlobal}, runeMsg("Z"), a)
	if !ok || got != actionResetLyricsOffset {
		t.Fatalf("tracklist Z resolved to %q ok=%v", got, ok)
	}
}
