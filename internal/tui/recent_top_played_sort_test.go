package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func recentSortTestApp() *App {
	a := testApp(
		library.Track{ID: "r1", Path: "/m/1.mp3", Title: "Zebra", Artist: "B", Album: "Beta", Year: "2001", FileFormat: "MP3", Duration: 5 * time.Minute},
		library.Track{ID: "r2", Path: "/m/2.mp3", Title: "apple", Artist: "A", Album: "Gamma", Year: "1999", FileFormat: "FLAC", Duration: 2 * time.Minute},
		library.Track{ID: "r3", Path: "/m/3.mp3", Title: "Album", Artist: "C", Album: "Alpha", Year: "2005", FileFormat: "WAV", Duration: 3 * time.Minute},
	)
	a.W, a.H = 100, 30
	a.activeOvl = overlayRecent
	now := time.Now()
	a.recentTracks = []library.Track{a.tracks[0], a.tracks[1], a.tracks[2]}
	a.recentTimes = []time.Time{now, now.Add(-time.Hour), now.Add(-2 * time.Hour)}
	a.recentLoaded = true
	a.recentCursor = 1 // r2 apple
	return a
}

func recentSortIDs(a *App) string {
	ids := make([]string, len(a.recentTracks))
	for i := range a.recentTracks {
		ids[i] = a.recentTracks[i].ID
	}
	return strings.Join(ids, ",")
}

func TestRecentSortCyclesAndKeepsCursor(t *testing.T) {
	a := recentSortTestApp()
	a.handleRecentKey(runeMsg("o"))
	if a.recentSort != recentSortTitle {
		t.Fatalf("recentSort = %v, want title", a.recentSort)
	}
	// Title: Album (r3), apple (r2), Zebra (r1).
	if got := recentSortIDs(a); got != "r3,r2,r1" {
		t.Fatalf("title sorted = %s", got)
	}
	if got, ok := a.recentTrackAtCursor(); !ok || got.ID != "r2" {
		t.Fatalf("cursor = %q ok=%v, want r2", got.ID, ok)
	}
	if !strings.Contains(a.statusMsg, "Title") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	// Times stay aligned with tracks.
	if len(a.recentTimes) != 3 || a.recentTimes[1].IsZero() {
		t.Fatalf("times not aligned: %v", a.recentTimes)
	}
	// Artist: A (r2), B (r1), C (r3).
	a.handleRecentKey(runeMsg("o"))
	if got := recentSortIDs(a); got != "r2,r1,r3" {
		t.Fatalf("artist sorted = %s", got)
	}
	// Duration: r2 2m, r3 3m, r1 5m.
	a.handleRecentKey(runeMsg("o"))
	if a.recentSort != recentSortAlbum {
		t.Fatalf("recentSort = %v, want album", a.recentSort)
	}
}

func TestRecentSortStableForEqualKeys(t *testing.T) {
	a := recentSortTestApp()
	a.recentTracks = []library.Track{
		{ID: "x", Title: "Same", Artist: "A"},
		{ID: "y", Title: "Same", Artist: "B"},
		{ID: "z", Title: "Same", Artist: "C"},
	}
	a.recentTimes = make([]time.Time, 3)
	a.recentSort = recentSortTitle
	a.applyRecentSort(recentSortTitle)
	if got := recentSortIDs(a); got != "x,y,z" {
		t.Fatalf("stable order = %s, want x,y,z", got)
	}
}

func TestRecentSortUnderFilter(t *testing.T) {
	a := recentSortTestApp()
	a.rQuery = "a"
	a.refreshRecentFilter()
	// "a" matches Zebra? no. Matches apple, Album (titles and artists A/C... artists B/A/C; default search matches title/artist/album).
	before := a.recentViewLen()
	if before == 0 {
		t.Fatal("filter matched nothing")
	}
	cur, ok := a.recentTrackAtCursor()
	if !ok {
		t.Fatal("no cursor track")
	}
	a.handleRecentKey(runeMsg("o"))
	if a.rQuery != "a" || a.rFiltered == nil {
		t.Fatal("filter cleared by sort")
	}
	afterCur, ok := a.recentTrackAtCursor()
	if !ok || afterCur.ID != cur.ID {
		t.Fatalf("cursor moved: %q -> %q", cur.ID, afterCur.ID)
	}
}

func TestRecentSortEmptyNoop(t *testing.T) {
	a := recentSortTestApp()
	a.recentTracks = nil
	a.recentTimes = nil
	a.statusMsg = ""
	a.handleRecentKey(runeMsg("o"))
	if a.recentSort != recentSortRecent || a.statusMsg != "" {
		t.Fatalf("empty sort changed state: sort=%v status=%q", a.recentSort, a.statusMsg)
	}
}

func TestRecentSortResetsOnClose(t *testing.T) {
	a := recentSortTestApp()
	a.handleRecentKey(runeMsg("o"))
	if a.recentSort != recentSortTitle {
		t.Fatal("sort did not advance")
	}
	a.handleRecentKey(runeMsg("esc"))
	if a.recentSort != recentSortRecent {
		t.Fatalf("sort after close = %v, want default", a.recentSort)
	}
	// Recent-first order restored (times newest first: r1, r2, r3).
	if got := recentSortIDs(a); got != "r1,r2,r3" {
		t.Fatalf("order after close = %s", got)
	}
}

func topPlayedSortTestApp() *App {
	a := recentSortTestApp()
	a.activeOvl = overlayTopPlayed
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	a.tpEntries = []store.PlayStatEntry{
		{Track: a.tracks[0], PlayCount: 5, LastPlayedAt: base},
		{Track: a.tracks[1], PlayCount: 3, LastPlayedAt: base.Add(time.Hour)},
		{Track: a.tracks[2], PlayCount: 9, LastPlayedAt: base.Add(2 * time.Hour)},
	}
	a.tpLoaded = true
	a.tpCursor = 1
	return a
}

func tpIDs(a *App) string {
	ids := make([]string, len(a.tpEntries))
	for i := range a.tpEntries {
		ids[i] = a.tpEntries[i].Track.ID
	}
	return strings.Join(ids, ",")
}

func TestTopPlayedSortCyclesAndRestoresDefault(t *testing.T) {
	a := topPlayedSortTestApp()
	if got := tpIDs(a); got != "r1,r2,r3" {
		t.Fatalf("setup order = %s", got)
	}
	a.handleTopPlayedKey(runeMsg("o")) // title: Album (r3), apple (r2), Zebra (r1)
	if a.tpSort != topPlayedSortTitle {
		t.Fatalf("tpSort = %v, want title", a.tpSort)
	}
	if got := tpIDs(a); got != "r3,r2,r1" {
		t.Fatalf("title sorted = %s", got)
	}
	if got, ok := a.topPlayedTrackAtCursor(); !ok || got.ID != "r2" {
		t.Fatalf("cursor = %q ok=%v, want r2", got.ID, ok)
	}
	if a.tpEntries[0].PlayCount != 9 {
		t.Fatalf("play counts changed by sort: %+v", a.tpEntries[0])
	}
	// Close restores play-count order (count desc): r3 (9), r1 (5), r2 (3).
	a.handleTopPlayedKey(runeMsg("esc"))
	if a.tpSort != topPlayedSortCount {
		t.Fatalf("tpSort after close = %v", a.tpSort)
	}
	if got := tpIDs(a); got != "r3,r1,r2" {
		t.Fatalf("order after close = %s, want r3,r1,r2", got)
	}
}

func TestTopPlayedSortTiesKeepCountOrder(t *testing.T) {
	a := topPlayedSortTestApp()
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	a.tpEntries = []store.PlayStatEntry{
		{Track: library.Track{ID: "x", Title: "Same", Artist: "A"}, PlayCount: 2, LastPlayedAt: base},
		{Track: library.Track{ID: "y", Title: "Same", Artist: "B"}, PlayCount: 7, LastPlayedAt: base},
	}
	a.tpSort = topPlayedSortTitle
	a.applyTopPlayedSort(topPlayedSortTitle)
	if got := tpIDs(a); got != "x,y" {
		t.Fatalf("tie order = %s, want x,y (stable)", got)
	}
}

func TestTopPlayedSortUnderFilterAndEmpty(t *testing.T) {
	a := topPlayedSortTestApp()
	a.tpQuery = "apple"
	a.refreshTopPlayedFilter()
	if a.topPlayedViewLen() != 1 {
		t.Fatalf("filtered view = %d, want 1", a.topPlayedViewLen())
	}
	a.handleTopPlayedKey(runeMsg("o"))
	if a.tpQuery != "apple" || a.topPlayedIndexOf(0) < 0 || a.tpEntries[a.topPlayedIndexOf(0)].Track.ID != "r2" {
		t.Fatalf("filter/selection broken after sort: query=%q", a.tpQuery)
	}
	b := topPlayedSortTestApp()
	b.tpEntries = nil
	b.statusMsg = ""
	b.handleTopPlayedKey(runeMsg("o"))
	if b.tpSort != topPlayedSortCount || b.statusMsg != "" {
		t.Fatalf("empty sort changed state: %v %q", b.tpSort, b.statusMsg)
	}
}

func TestOverlaySortKeymapAndReadme(t *testing.T) {
	a := recentSortTestApp()
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("o"), a); !ok || got != actionReplaySort {
		t.Fatalf("o in recent overlay = %q, want replay.sort", got)
	}
	b := topPlayedSortTestApp()
	if got, ok := registry.Resolve(b.activeScopes(), runeMsg("o"), b); !ok || got != actionTopPlayedSort {
		t.Fatalf("o in top played overlay = %q, want top_played.sort", got)
	}
	table := ReadmeKeyTables()
	if !strings.Contains(table, "Sort recent history") || !strings.Contains(table, "Sort top played") {
		t.Fatal("README key tables missing overlay sort entries")
	}
}
