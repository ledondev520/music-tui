package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func sortDescApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	restoreLangIcons(t)
	SetLang(LangEN)
	st := openActionTestStore(t)
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	tracks := []library.Track{
		{ID: "t1", Path: "/m/1.mp3", Title: "Alpha", Artist: "A", Album: "One"},
		{ID: "t2", Path: "/m/2.mp3", Title: "Bravo", Artist: "B", Album: "Two"},
		{ID: "t3", Path: "/m/3.mp3", Title: "Charlie", Artist: "C", Album: "Three"},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	a := testApp(tracks...)
	a.st = st
	a.W, a.H = 100, 24
	a.activeTab = tabLocal
	a.view = libraryViewTracks
	a.sortOrder = library.SortTitle
	library.SortTracks(a.tracks, a.sortOrder)
	a.applyFilter()
	return a, st
}

func TestSortDescTogglePersistAndCursor(t *testing.T) {
	a, st := sortDescApp(t)
	a.cursorPos = 1 // Bravo
	a.cursorTrack().Title = "Bravo"
	a.handleKey(runeMsg("O"))
	if !a.sortDesc {
		t.Fatal("O did not enable descending")
	}
	got := make([]string, 0, a.filteredLen())
	for i := 0; i < a.filteredLen(); i++ {
		got = append(got, a.filteredTrack(i).Title)
	}
	if strings.Join(got, ",") != "Charlie,Bravo,Alpha" {
		t.Fatalf("order = %v", got)
	}
	if a.filteredTrack(a.cursorPos).ID != "t2" {
		t.Fatalf("cursor moved off Bravo: pos=%d", a.cursorPos)
	}
	if raw, _ := st.GetSetting(store.KeySortDesc); raw != store.ValSortDescYes {
		t.Fatalf("setting = %q", raw)
	}
	if !strings.Contains(a.statusMsg, "↓") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	// o resets descending and moves to the next field.
	a.handleKey(runeMsg("o"))
	if a.sortDesc || a.sortOrder != library.SortAlbum {
		t.Fatalf("after o: desc=%v order=%v", a.sortDesc, a.sortOrder)
	}
	if raw, _ := st.GetSetting(store.KeySortDesc); raw != store.ValSortDescNo {
		t.Fatalf("setting after o = %q", raw)
	}
	// Persisted descending restores at startup through restorePreferences.
	if err := st.SetSetting(store.KeySortDesc, store.ValSortDescYes); err != nil {
		t.Fatal(err)
	}
	if !restorePreferences(st).sortDesc {
		t.Fatal("restorePreferences did not read sort_desc")
	}
}

func TestSortDescQueueAndPlaylist(t *testing.T) {
	a, st := sortDescApp(t)
	// Queue overlay: add t1,t2,t3, sort asc then desc then undo.
	a.ids = []string{"t1", "t2", "t3"}
	a.activeOvl = overlayQueue
	a.queueSortOrder = library.SortAlbum
	_, _ = a.Update(scanDoneMsg{tracks: a.tracks})
	a.cursor = 0
	a.handleKey(runeMsg("O"))
	if !a.queueSortDesc {
		t.Fatal("O did not enable queue descending")
	}
	if a.statusMsg != T("sort_desc_on") {
		t.Fatalf("queue status = %q", a.statusMsg)
	}
	if a.ids[0] != "t2" || a.ids[2] != "t1" {
		t.Fatalf("queue ids = %v", a.ids)
	}
	// Undo restores the previous order.
	a.handleKey(runeMsg("u"))
	if a.ids[0] != "t1" || a.ids[2] != "t3" {
		t.Fatalf("after undo queue = %v", a.ids)
	}
	a.activeOvl = overlayNone
	// Playlist track level: O toggles descending and is undoable.
	pl, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"t1", "t2", "t3"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	pls, err := st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	a.playlists = pls
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	a.listCursor = 1
	a.plTrackIDSet = nil
	a.plTracks = append([]library.Track(nil), a.tracks...)
	a.plSortOrder = library.SortAlbum
	a.trackCursor = 0
	act, ok := registry.Resolve(a.activeScopes(), runeMsg("O"), a)
	if !ok || act != actionPlaylistSortDesc {
		t.Fatalf("playlist O resolved to %q ok=%v", act, ok)
	}
	cmd := a.handleSharedTrackListAction(a.playlistTrackCtx(), actionPlaylistSortDesc, runeMsg("O"))
	if !a.plSortDesc || a.plTracks[0].ID != "t2" {
		t.Fatalf("playlist desc=%v tracks=%v", a.plSortDesc, a.plTracks)
	}
	if a.statusMsg != T("sort_desc_on") {
		t.Fatalf("playlist status = %q", a.statusMsg)
	}
	if cmd == nil {
		t.Fatal("expected reorder command")
	}
}

func TestSortDescKeymapScopes(t *testing.T) {
	a, _ := sortDescApp(t)
	if got, ok := registry.Resolve([]Scope{scopeLocalTracks, scopeTracklist, scopeGlobal}, runeMsg("O"), a); !ok || got != actionCycleSortDesc {
		t.Fatalf("local O -> %q ok=%v", got, ok)
	}
	if got, ok := registry.Resolve([]Scope{scopeGroup, scopeLocalGroups, scopeGlobal}, runeMsg("O"), a); !ok || got != actionCycleSortDesc {
		t.Fatalf("group O -> %q ok=%v", got, ok)
	}
	if got, ok := registry.Resolve([]Scope{scopeOverlayQueue, scopeGlobal}, runeMsg("O"), a); !ok || got != actionQueueSortDesc {
		t.Fatalf("queue O -> %q ok=%v", got, ok)
	}
	if got, ok := registry.Resolve([]Scope{scopePlaylistTracks, scopeTracklist, scopeGlobal}, runeMsg("O"), a); !ok || got != actionPlaylistSortDesc {
		t.Fatalf("playlist O -> %q ok=%v", got, ok)
	}
	if got, ok := registry.Resolve([]Scope{scopeOverlayRecent, scopeGlobal}, runeMsg("O"), a); ok && (got == actionCycleSortDesc || got == actionQueueSortDesc || got == actionPlaylistSortDesc) {
		t.Fatalf("recent overlay resolved O to %q", got)
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, T("action_sort_desc")) {
		t.Fatal("README table missing sort-desc action")
	}
	_ = tea.KeyMsg{}
	_ = time.Second
}
