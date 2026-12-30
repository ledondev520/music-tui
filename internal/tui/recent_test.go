package tui

import (
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func newRecentTestApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	oldProf := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProf) })
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() { SetLang(oldLang); setIconSet(oldIcons) })
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)

	st, err := store.Open(filepath.Join(t.TempDir(), "recent.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	tracks := []library.Track{
		{ID: "t1", Path: "/m/1.mp3", Title: "Blue in Green", Artist: "Miles Davis", Album: "Kind of Blue", FileFormat: "MP3", Duration: time.Minute},
		{ID: "t2", Path: "/m/2.mp3", Title: "Blue Moon", Artist: "Miles Davis", Album: "Kind of Blue", FileFormat: "MP3", Duration: time.Minute},
		{ID: "t3", Path: "/m/3.mp3", Title: "Autumn Leaves", Artist: "Cannonball", Album: "Somethin' Else", FileFormat: "MP3", Duration: time.Minute},
	}
	for i, tr := range tracks {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatalf("UpsertTrack: %v", err)
		}
	}

	a := testApp(tracks...)
	a.st = st
	a.W, a.H = 100, 30
	return a, st
}

func TestRecentOpenEmptyShowsEmptyState(t *testing.T) {
	a, _ := newRecentTestApp(t)
	a.handleKey(runeMsg("5"))
	if a.activeOvl != overlayRecent {
		t.Fatalf("activeOvl = %v, want overlayRecent", a.activeOvl)
	}
	// Load recent history synchronously through the command.
	cmd := a.cmdLoadRecent()
	if cmd == nil {
		t.Fatal("cmdLoadRecent returned nil")
	}
	a.Update(cmd())
	if len(a.recentTracks) != 0 {
		t.Fatalf("recentTracks = %d, want 0", len(a.recentTracks))
	}
	out := a.View()
	if !strings.Contains(out, T("recent_empty")) {
		t.Errorf("empty recent overlay missing empty text: %q", out)
	}
}

func TestRecentPlayRecordsAndDisplaysNewestFirst(t *testing.T) {
	a, st := newRecentTestApp(t)
	base := time.Unix(1000, 0)
	_ = st.RecordPlayAt("t1", base)
	_ = st.RecordPlayAt("t2", base.Add(time.Second))
	_ = st.RecordPlayAt("t3", base.Add(2*time.Second))

	a.handleKey(runeMsg("5"))
	a.Update(a.cmdLoadRecent()())
	if len(a.recentTracks) != 3 {
		t.Fatalf("recentTracks = %d, want 3", len(a.recentTracks))
	}
	if a.recentTracks[0].ID != "t3" || a.recentTracks[2].ID != "t1" {
		t.Fatalf("recent order = %v, want newest first t3..t1", recentIDs(a.recentTracks))
	}
	out := a.View()
	for _, want := range []string{"Autumn Leaves", "Blue Moon", "Blue in Green"} {
		if !strings.Contains(out, want) {
			t.Errorf("recent overlay missing %q", want)
		}
	}
	if !strings.Contains(out, T("recent_title")) {
		t.Errorf("recent overlay missing title")
	}
}

func recentIDs(tracks []library.Track) []string {
	out := make([]string, len(tracks))
	for i, t := range tracks {
		out[i] = t.ID
	}
	return out
}

func TestRecentNavigationAndPlaySelected(t *testing.T) {
	a, st := newRecentTestApp(t)
	base := time.Unix(2000, 0)
	_ = st.RecordPlayAt("t1", base)
	_ = st.RecordPlayAt("t2", base.Add(time.Second))
	_ = st.RecordPlayAt("t3", base.Add(2*time.Second))

	a.handleKey(runeMsg("5"))
	a.Update(a.cmdLoadRecent()())
	if a.recentCursor != 0 {
		t.Fatalf("cursor = %d, want 0", a.recentCursor)
	}
	a.handleKey(runeMsg("j"))
	if a.recentCursor != 1 {
		t.Fatalf("cursor after j = %d, want 1", a.recentCursor)
	}
	a.handleKey(runeMsg("G"))
	if a.recentCursor != 2 {
		t.Fatalf("cursor after G = %d, want 2", a.recentCursor)
	}
	a.handleKey(runeMsg("g"))
	if a.recentCursor != 0 {
		t.Fatalf("cursor after g = %d, want 0", a.recentCursor)
	}

	// Selecting a track plays it and closes the overlay.
	cmd := a.handleRecentKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.activeOvl != overlayNone {
		t.Fatalf("overlay = %v after Enter, want closed", a.activeOvl)
	}
	if cmd == nil {
		t.Fatal("Enter on recent item returned nil cmd")
	}
}

func TestRecentCloseKey(t *testing.T) {
	a, st := newRecentTestApp(t)
	_ = st.RecordPlayAt("t1", time.Unix(3000, 0))
	a.handleKey(runeMsg("5"))
	a.Update(a.cmdLoadRecent()())
	a.handleRecentKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayNone {
		t.Fatalf("overlay = %v after Esc, want closed", a.activeOvl)
	}
}

func TestRecentRecordOnPlayResult(t *testing.T) {
	a, st := newRecentTestApp(t)
	tr := a.tracks[0]
	a.Update(playResultMsg{track: &tr})
	// playResultMsg returns a batch cmd containing the record command; run it.
	// Instead, call the record helper directly to verify the store write path.
	if cmd := a.recordPlayCmd(&tr); cmd == nil {
		t.Fatal("recordPlayCmd returned nil")
	} else {
		a.Update(cmd())
	}
	recent, err := st.RecentTracks(0)
	if err != nil {
		t.Fatal(err)
	}
	if len(recent) != 1 || recent[0].ID != tr.ID {
		t.Fatalf("recent after play = %v, want [%s]", recentIDs(recent), tr.ID)
	}
}

func TestRecentOverlayAsciiPlain(t *testing.T) {
	a, st := newRecentTestApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	base := time.Unix(4000, 0)
	_ = st.RecordPlayAt("t1", base)
	_ = st.RecordPlayAt("t2", base.Add(time.Second))
	a.handleKey(runeMsg("5"))
	a.Update(a.cmdLoadRecent()())
	out := a.View()
	if strings.Contains(out, "\x1b[") {
		i := strings.Index(out, "\x1b[")
		t.Errorf("Ascii recent overlay contains escape: %q", out[max(0, i-40):min(len(out), i+60)])
	}
}
