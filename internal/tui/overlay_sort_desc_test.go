package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func overlaySortDescApp(t *testing.T) (*App, []library.Track) {
	t.Helper()
	restoreLangIcons(t)
	SetLang(LangEN)
	tracks := []library.Track{
		{ID: "t1", Path: "/m/1.mp3", Title: "Alpha", Artist: "A", Album: "One", Duration: 1 * time.Minute},
		{ID: "t2", Path: "/m/2.mp3", Title: "Bravo", Artist: "B", Album: "Two", Duration: 2 * time.Minute},
		{ID: "t3", Path: "/m/3.mp3", Title: "Charlie", Artist: "C", Album: "Three", Duration: 3 * time.Minute},
	}
	a := testApp(tracks...)
	a.W, a.H = 100, 24
	a.currentView = viewNormal
	a.activeTab = tabLocal
	return a, tracks
}

func TestOverlaySortDescRecent(t *testing.T) {
	a, tracks := overlaySortDescApp(t)
	now := time.Now()
	a.recentTracks = append([]library.Track(nil), tracks...)
	a.recentTimes = []time.Time{now.Add(-3 * time.Minute), now.Add(-2 * time.Minute), now.Add(-time.Minute)}
	a.activeOvl = overlayRecent
	before := a.recentTrackIDSequence()
	if strings.Join(before, ",") != "t1,t2,t3" {
		t.Fatalf("initial = %v", before)
	}
	a.recentCursor = 1
	// Recent sort cycle starts at recentSortRecent; move to a field first (t3
	// is also the alphabetically last title) then reverse.
	a.recentSort = recentSortTitle
	a.applyRecentSort(a.recentSort)
	a.handleKey(runeMsg("O"))
	if !a.recentSortDesc {
		t.Fatal("O did not enable recent descending")
	}
	if got := strings.Join(a.recentTrackIDSequence(), ","); got != "t3,t2,t1" {
		t.Fatalf("after O = %s", got)
	}
	if a.statusMsg != T("sort_desc_on") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	if cur, ok := a.recentTrackAtCursor(); !ok || cur.ID != "t2" {
		t.Fatalf("cursor track = %+v ok=%v", cur, ok)
	}
	// Undo restores the pre-toggle order.
	a.handleKey(runeMsg("u"))
	if got := strings.Join(a.recentTrackIDSequence(), ","); got != "t1,t2,t3" {
		t.Fatalf("after undo = %s", got)
	}
	if a.recentSortDesc {
		t.Fatal("undo did not reset direction")
	}
	// Toggle off directly after a field sort keeps the field.
	a.handleKey(runeMsg("O"))
	a.handleKey(runeMsg("O"))
	if a.recentSortDesc || a.statusMsg != T("sort_desc_off") {
		t.Fatalf("second O: desc=%v status=%q", a.recentSortDesc, a.statusMsg)
	}
	if got := strings.Join(a.recentTrackIDSequence(), ","); got != "t3,t2,t1" {
		t.Fatalf("after second O = %s", got)
	}
}

func TestOverlaySortDescTopPlayed(t *testing.T) {
	a, tracks := overlaySortDescApp(t)
	a.tpEntries = []store.PlayStatEntry{
		{Track: tracks[0], PlayCount: 5},
		{Track: tracks[1], PlayCount: 3},
		{Track: tracks[2], PlayCount: 1},
	}
	a.tpSort = topPlayedSortCount
	a.activeOvl = overlayTopPlayed
	a.tpCursor = 0
	a.handleKey(runeMsg("O"))
	if !a.tpSortDesc || a.statusMsg != T("sort_desc_on") {
		t.Fatalf("desc=%v status=%q", a.tpSortDesc, a.statusMsg)
	}
	if got := a.topPlayedTrackIDSequence(); strings.Join(got, ",") != "t3,t2,t1" {
		t.Fatalf("after O = %v", got)
	}
	if cur, ok := a.topPlayedTrackAtCursor(); !ok || cur.ID != "t1" {
		t.Fatalf("cursor = %+v ok=%v", cur, ok)
	}
	a.handleKey(runeMsg("u"))
	if a.tpSortDesc || strings.Join(a.topPlayedTrackIDSequence(), ",") != "t1,t2,t3" {
		t.Fatalf("undo: desc=%v ids=%v", a.tpSortDesc, a.topPlayedTrackIDSequence())
	}
}

func TestOverlaySortDescDuplicates(t *testing.T) {
	a := duplicateOverlayApp()
	oldProf := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProf) })
	lipgloss.SetColorProfile(termenv.Ascii)
	a.handleKey(runeMsg("7"))
	if a.activeOvl != overlayDuplicates {
		t.Fatalf("overlay = %v", a.activeOvl)
	}
	a.handleKey(runeMsg("O"))
	if !a.dupSortDesc || a.statusMsg != T("sort_desc_on") {
		t.Fatalf("desc=%v status=%q", a.dupSortDesc, a.statusMsg)
	}
	if a.dupOrder == nil {
		t.Fatal("identity descending should still carry an explicit order")
	}
	out := auditANSI.ReplaceAllString(a.View(), "")
	if !strings.Contains(out, T("sort_desc_suffix")) {
		t.Fatalf("title missing desc marker:\n%s", out)
	}
	// o resets direction and advances the field.
	a.handleKey(runeMsg("o"))
	if a.dupSortDesc || a.dupSort == duplicatesSortIdentity {
		t.Fatalf("after o: desc=%v sort=%v", a.dupSortDesc, a.dupSort)
	}
	// Opening the overlay again resets direction.
	a.handleKey(runeMsg("7"))
	if a.activeOvl != overlayDuplicates {
		t.Fatalf("reopen overlay = %v", a.activeOvl)
	}
	if a.dupSortDesc {
		t.Fatal("reopen kept descending state")
	}
}

func TestOverlaySortDescKeymapScopes(t *testing.T) {
	a, _ := overlaySortDescApp(t)
	cases := []struct {
		scope Scope
		want  ActionID
	}{
		{scopeOverlayRecent, actionReplaySortDesc},
		{scopeOverlayTopPlayed, actionTopPlayedSortDesc},
		{scopeOverlayDuplicates, actionDuplicatesSortDesc},
	}
	for _, tc := range cases {
		if got, ok := registry.Resolve([]Scope{tc.scope, scopeGlobal}, runeMsg("O"), a); !ok || got != tc.want {
			t.Fatalf("%s O -> %q ok=%v", tc.scope, got, ok)
		}
	}
	if got, ok := registry.Resolve([]Scope{scopeOverlayHelp, scopeGlobal}, runeMsg("O"), a); ok && got == actionReplaySortDesc {
		t.Fatal("help resolved O to recent sort-desc")
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, T("action_duplicates_sort_desc")) {
		t.Fatal("README table missing duplicates sort-desc")
	}
}
