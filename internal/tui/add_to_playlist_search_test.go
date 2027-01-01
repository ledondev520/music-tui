package tui

import (
	"github.com/charmbracelet/bubbles/textinput"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func addToPlaylistSearchApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	restoreLangIcons(t)
	SetLang(LangEN)
	st := openActionTestStore(t)
	tracks := []library.Track{
		{ID: "t1", Path: "/m/1.mp3", Title: "One", Artist: "A", Album: "Alpha"},
		{ID: "t2", Path: "/m/2.mp3", Title: "Two", Artist: "B", Album: "Beta"},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	pls := []store.Playlist{{ID: store.FavoritesPlaylistID, Name: "Favorites"}}
	for _, name := range []string{"Night Drive", "Morning Mix", "Night Owl"} {
		pl, err := st.CreatePlaylist(name)
		if err != nil {
			t.Fatal(err)
		}
		pls = append(pls, pl)
	}
	a := testApp(tracks...)
	a.st = st
	a.W, a.H = 100, 30
	a.nameInput = textinput.New()
	a.playlists = pls
	a.ids = []string{"t1", "t2"}
	a.activeTab = tabLocal
	// Open the picker for t1 from the local track list.
	cmd := a.handleKey(runeMsg("a"))
	if cmd != nil {
		t.Fatalf("opening picker returned unexpected cmd")
	}
	if a.activeOvl != overlayAddToPlaylist {
		t.Fatalf("overlay = %v, want add-to-playlist", a.activeOvl)
	}
	a.cursor = 1 // t2 when confirming
	return a, st
}

func TestAddToPlaylistSearchFiltersAndConfirms(t *testing.T) {
	a, st := addToPlaylistSearchApp(t)
	if got, ok := registry.Resolve([]Scope{scopeOverlayAddList, scopeGlobal}, runeMsg("/"), a); !ok || got != actionSearch {
		t.Fatalf("/ in add-to-playlist resolved to %q ok=%v", got, ok)
	}
	cmd := a.handleAddToPlaylistKey(runeMsg("/"))
	if a.activeOvl != overlayAddToPlaylistSearch {
		t.Fatalf("overlay = %v, want search", a.activeOvl)
	}
	_ = cmd
	for _, r := range "night" {
		a.handleAddToPlaylistKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if a.searchInput.Value() != "night" || a.ovlPlQuery != "night" {
		t.Fatalf("query = %q / %q", a.searchInput.Value(), a.ovlPlQuery)
	}
	if a.ovlPlaylistViewLen() != 2 {
		t.Fatalf("filtered playlists = %d, want 2", a.ovlPlaylistViewLen())
	}
	if got := a.ovlPlaylistAt(0).Name; got != "Night Drive" {
		t.Fatalf("first = %q", got)
	}
	// Navigate down to Night Owl and confirm with Enter in the input.
	a.handleAddToPlaylistKey(tea.KeyMsg{Type: tea.KeyDown})
	if a.ovlPlCursor != 1 || a.ovlPlaylistAt(1).Name != "Night Owl" {
		t.Fatalf("cursor=%d playlist=%q", a.ovlPlCursor, a.ovlPlaylistAt(1).Name)
	}
	out := auditANSI.ReplaceAllString(a.View(), "")
	if !strings.Contains(out, T("search_filter_active")[:0]+"night") {
		t.Fatalf("search overlay output missing query:\n%s", out)
	}
	msg := a.handleAddToPlaylistKey(tea.KeyMsg{Type: tea.KeyEnter})()
	if a.activeOvl != overlayNone {
		t.Fatalf("overlay = %v after confirm", a.activeOvl)
	}
	if msg == nil {
		t.Fatal("confirm returned nil cmd")
	}
	if m, ok := msg.(playlistTracksLoadedMsg); ok {
		_ = m
	}
	pl, err := st.GetPlaylistByName("Night Owl")
	if err != nil {
		t.Fatal(err)
	}
	got, _ := st.GetPlaylistTracks(pl.ID)
	if len(got) != 1 || got[0].ID != "t1" {
		t.Fatalf("Night Owl tracks = %v, want [t1]", got)
	}
}

func TestAddToPlaylistSearchEscAndClear(t *testing.T) {
	a, _ := addToPlaylistSearchApp(t)
	_ = a.handleAddToPlaylistKey(runeMsg("/"))
	a.searchInput.SetValue("morning")
	a.applyOvlPlaylistFilter()
	if a.ovlPlaylistViewLen() != 1 || a.ovlPlaylistAt(0).Name != "Morning Mix" {
		t.Fatalf("filtered = %d %q", a.ovlPlaylistViewLen(), a.ovlPlaylistAt(0).Name)
	}
	// Close the input keeping the filter active: the overlay shows the
	// query chip and navigation stays on the filtered rows.
	a.handleAddToPlaylistKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayAddToPlaylist || a.ovlPlQuery != "morning" || a.ovlPlaylistViewLen() != 1 {
		t.Fatalf("overlay after esc = %v q=%q view=%d", a.activeOvl, a.ovlPlQuery, a.ovlPlaylistViewLen())
	}
	out := auditANSI.ReplaceAllString(a.View(), "")
	if !strings.Contains(out, "morning") {
		t.Fatalf("closed-input filter chip missing:\n%s", out)
	}
	if got, ok := registry.Resolve([]Scope{scopeOverlayAddList, scopeGlobal}, tea.KeyMsg{Type: tea.KeyEsc}, a); !ok || got != actionClearFilter {
		t.Fatalf("esc with filter resolved to %q ok=%v", got, ok)
	}
	a.handleAddToPlaylistKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayAddToPlaylist || a.ovlPlQuery != "" || a.ovlPlaylistViewLen() != 4 {
		t.Fatalf("after clear: ovl=%v q=%q view=%d", a.activeOvl, a.ovlPlQuery, a.ovlPlaylistViewLen())
	}
	// Second Esc closes the overlay.
	a.handleAddToPlaylistKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayNone || a.ovlPlQuery != "" || a.ovlPlFiltered != nil {
		t.Fatalf("after close: ovl=%v q=%q filtered=%v", a.activeOvl, a.ovlPlQuery, a.ovlPlFiltered)
	}
}

func TestAddToPlaylistSearchNoMatchAndNewPlaylist(t *testing.T) {
	a, st := addToPlaylistSearchApp(t)
	_ = a.handleAddToPlaylistKey(runeMsg("/"))
	a.searchInput.SetValue("zzz")
	a.applyOvlPlaylistFilter()
	if a.ovlPlaylistViewLen() != 0 {
		t.Fatalf("no-match view = %d", a.ovlPlaylistViewLen())
	}
	out := auditANSI.ReplaceAllString(a.View(), "")
	if !strings.Contains(out, "zzz") || !strings.Contains(out, T("search_clear_hint")) {
		t.Fatalf("no-match empty state missing query/hint:\n%s", out)
	}
	// Enter on an empty filtered list closes the overlay without adding.
	a.handleAddToPlaylistKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.activeOvl != overlayNone {
		t.Fatalf("overlay = %v after empty confirm", a.activeOvl)
	}
	pls, _ := st.GetPlaylists()
	for _, pl := range pls {
		if pl.TrackCount != 0 {
			t.Fatalf("empty confirm modified %s", pl.Name)
		}
	}
	// Reopen, search, then start the new-playlist flow: the create prompt wins
	// over the search input.
	a.activeOvl = overlayAddToPlaylist
	a.ovlPlaylists = pls
	a.ovlPlCursor = 0
	a.ovlPlFiltered = nil
	a.ovlPlQuery = ""
	_ = a.handleAddToPlaylistKey(runeMsg("/"))
	a.searchInput.SetValue("night")
	a.applyOvlPlaylistFilter()
	// The create flow is a browse-mode action; leave search state (keeping
	// the filter) and press N.
	a.activeOvl = overlayAddToPlaylist
	a.searchInput.Blur()
	_, _ = a.Update(runeMsg("N"))
	if !a.overlayCreating {
		t.Fatal("N did not arm overlayCreating")
	}
	a.nameInput.SetValue("Fresh")
	_, cmd := a.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("create confirm returned nil cmd")
	}
	msg := cmd().(playlistsLoadedMsg)
	if msg.err != nil {
		t.Fatal(msg.err)
	}
	pl, err := st.GetPlaylistByName("Fresh")
	if err != nil {
		t.Fatal(err)
	}
	got, _ := st.GetPlaylistTracks(pl.ID)
	if len(got) != 1 || got[0].ID != "t1" {
		t.Fatalf("Fresh tracks = %v, want [t1]", got)
	}
	if a.ovlPlQuery != "" || a.ovlPlFiltered != nil {
		t.Fatalf("close left filter state: q=%q filtered=%v", a.ovlPlQuery, a.ovlPlFiltered)
	}
}

func TestAddToPlaylistSearchRefreshesOnPlaylistLoad(t *testing.T) {
	a, _ := addToPlaylistSearchApp(t)
	_ = a.handleAddToPlaylistKey(runeMsg("/"))
	a.searchInput.SetValue("night")
	a.applyOvlPlaylistFilter()
	if a.ovlPlaylistViewLen() != 2 {
		t.Fatalf("night view = %d, want 2", a.ovlPlaylistViewLen())
	}
	// Playlist refresh arrives with a new list: the filter is recomputed from
	// the new playlists and the cursor is clamped to the new view.
	_, _ = a.Update(playlistsLoadedMsg{playlists: []store.Playlist{
		{ID: "x1", Name: "Night Drive"},
		{ID: "x2", Name: "Night Walk"},
		{ID: "x3", Name: "Night Owl"},
	}})
	if a.ovlPlaylistViewLen() != 3 {
		t.Fatalf("refreshed view = %d, want 3", a.ovlPlaylistViewLen())
	}
	// Help overlay remembers the browse overlay and returns to it; the
	// filtered view survives the round trip.
	a.handleAddToPlaylistKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayAddToPlaylist || a.ovlPlQuery != "night" {
		t.Fatalf("after input esc: overlay=%v q=%q", a.activeOvl, a.ovlPlQuery)
	}
	_, _ = a.Update(runeMsg("?"))
	if a.activeOvl != overlayHelp {
		t.Fatalf("overlay = %v, want help", a.activeOvl)
	}
	_, _ = a.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayAddToPlaylist || a.ovlPlQuery != "night" {
		t.Fatalf("overlay after help esc = %v q=%q", a.activeOvl, a.ovlPlQuery)
	}
}
