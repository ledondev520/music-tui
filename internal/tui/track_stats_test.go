package tui

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func newTrackStatsApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	oldLang := ActiveLang()
	t.Cleanup(func() { SetLang(oldLang) })
	SetLang(LangEN)
	oldProf := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProf) })
	lipgloss.SetColorProfile(termenv.Ascii)

	st, err := store.Open(filepath.Join(t.TempDir(), "stats.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	tracks := []library.Track{
		{ID: "t1", Path: "/m/1.mp3", Title: "Blue in Green", Artist: "Miles", Album: "Kind of Blue", FileFormat: "MP3"},
		{ID: "t2", Path: "/m/2.mp3", Title: "Blue Moon", Artist: "Miles", Album: "Kind of Blue", FileFormat: "MP3"},
	}
	for i, tr := range tracks {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	a := testApp(tracks...)
	a.st = st
	a.W, a.H = 100, 30
	a.activeTab = tabLocal
	a.view = libraryViewTracks
	a.cursorPos = 0
	return a, st
}

func openInfo(t *testing.T, a *App) {
	t.Helper()
	cmd := a.handleKey(runeMsg("i"))
	if a.activeOvl != overlayInfo {
		t.Fatalf("overlay = %v, want info", a.activeOvl)
	}
	if cmd != nil {
		if msg, ok := cmd().(trackStatsLoadedMsg); ok {
			a.Update(msg)
		}
	}
}

func TestTrackStatsShownInInfoOverlay(t *testing.T) {
	a, st := newTrackStatsApp(t)
	base := time.Now().Add(-10 * time.Minute)
	if err := st.RecordPlayAt("t1", base); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("t1", base.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	openInfo(t, a)
	out := a.View()
	if !strings.Contains(out, T("label_play_count")) {
		t.Fatalf("info overlay missing play count label:\n%s", out)
	}
	if !strings.Contains(out, "2") {
		t.Fatalf("info overlay missing play count value:\n%s", out)
	}
	if !strings.Contains(out, T("label_last_played")) {
		t.Fatalf("info overlay missing last played label:\n%s", out)
	}
	if !strings.Contains(out, "9 min ago") && !strings.Contains(out, "10 min ago") {
		t.Fatalf("info overlay missing relative last played time:\n%s", out)
	}
	if strings.Contains(out, "\x1b[") {
		t.Fatal("Ascii info overlay with stats contains SGR")
	}
}

func TestTrackStatsHiddenWhenNoPlays(t *testing.T) {
	a, _ := newTrackStatsApp(t)
	openInfo(t, a)
	out := a.View()
	if strings.Contains(out, T("label_play_count")) || strings.Contains(out, T("label_last_played")) {
		t.Fatalf("info overlay shows stats for unplayed track:\n%s", out)
	}
}

func TestTrackStatsStaleMessageIgnored(t *testing.T) {
	a, _ := newTrackStatsApp(t)
	a.infoStatsTrackID = "t2"
	a.Update(trackStatsLoadedMsg{trackID: "t1", stats: store.PlayStat{PlayCount: 5, LastPlayedAt: time.Now()}})
	if a.infoStats.PlayCount != 0 {
		t.Fatalf("stale stats applied: %+v", a.infoStats)
	}
	a.Update(trackStatsLoadedMsg{trackID: "t2", stats: store.PlayStat{PlayCount: 3}})
	if a.infoStats.PlayCount != 3 {
		t.Fatalf("matching stats not applied: %+v", a.infoStats)
	}
}

func TestTrackStatsReloadOnReopenForOtherTrack(t *testing.T) {
	a, st := newTrackStatsApp(t)
	_ = st.RecordPlayAt("t1", time.Now())
	openInfo(t, a)
	if a.infoStats.PlayCount != 1 || a.infoStatsTrackID != "t1" {
		t.Fatalf("stats for t1 = %+v id=%q", a.infoStats, a.infoStatsTrackID)
	}
	a.handleInfoKey(tea.KeyMsg{Type: tea.KeyEsc})
	a.cursorPos = 1
	openInfo(t, a)
	if a.infoStatsTrackID != "t2" || a.infoStats.PlayCount != 0 {
		t.Fatalf("stats for t2 = %+v id=%q, want zero t2", a.infoStats, a.infoStatsTrackID)
	}
}

func TestTrackStatsNilStoreNoPanic(t *testing.T) {
	a := testApp(library.Track{ID: "t1", Title: "One", Artist: "A"})
	a.W, a.H = 100, 30
	a.activeTab = tabLocal
	openInfo(t, a)
	out := a.View()
	if strings.Contains(out, T("label_play_count")) {
		t.Fatalf("stats shown without store:\n%s", out)
	}
}
