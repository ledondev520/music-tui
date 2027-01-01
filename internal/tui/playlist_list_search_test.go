package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/store"
)

func newPlaylistListSearchApp() *App {
	a := testApp()
	a.W, a.H = 100, 30
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.searchInput = textinput.New()
	a.mqPlRow = NewMarquee("", marqueeSep)
	a.playlists = []store.Playlist{
		{ID: store.FavoritesPlaylistID, Name: "Favorites", TrackCount: 3},
		{ID: "p1", Name: "Night Drive", TrackCount: 5},
		{ID: "p2", Name: "Morning Mix", TrackCount: 2},
		{ID: "p3", Name: "Night Owl", TrackCount: 7},
	}
	return a
}

func (a *App) openPlaylistListSearch(t *testing.T) {
	t.Helper()
	if a.activeTab != tabPlaylist || a.depth != playlistDepthList {
		t.Fatal("test app not at playlist list level")
	}
	action, ok := registry.Resolve([]Scope{scopePlaylistList, scopeGlobal}, runeMsg("/"), a)
	if !ok || action != actionSearch {
		t.Fatalf("slash resolved to %q ok=%v, want %q", action, ok, actionSearch)
	}
	if cmd := a.handlePlaylistListKey(runeMsg("/")); cmd == nil && a.activeOvl != overlaySearch {
		t.Fatal("slash did not open search overlay")
	}
	if a.activeOvl != overlaySearch {
		t.Fatalf("activeOvl = %v, want overlaySearch", a.activeOvl)
	}
}

func (a *App) typePlaylistListQuery(q string) {
	a.searchInput.SetValue(q)
	a.applyPlaylistListFilter()
	a.syncPlaylistRowMarquee()
}

func TestPlaylistListSearchFiltersOnlyPlaylists(t *testing.T) {
	a := newPlaylistListSearchApp()
	a.openPlaylistListSearch(t)
	for _, r := range "night" {
		a.handleSearchKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if a.searchInput.Value() != "night" {
		t.Fatalf("input = %q, want night", a.searchInput.Value())
	}
	if a.playlistListViewLen() != 2 {
		t.Fatalf("filtered playlists = %d, want 2", a.playlistListViewLen())
	}
	if got := a.playlistListAt(0); got.ID != "p1" {
		t.Fatalf("first result = %q, want p1", got.ID)
	}
	if got := a.playlistListAt(1); got.ID != "p3" {
		t.Fatalf("second result = %q, want p3", got.ID)
	}
	if a.plSearchQuery != "" || a.plFiltered != nil {
		t.Fatal("playlist track-level filter was touched by list search")
	}
	if a.filteredLen() != 0 && a.searchInput.Value() != "night" {
		t.Fatal("local filter unexpectedly rebuilt")
	}
}

func TestPlaylistListSearchCursorAndOpen(t *testing.T) {
	a := newPlaylistListSearchApp()
	a.openPlaylistListSearch(t)
	a.typePlaylistListQuery("night")
	a.handleSearchKey(tea.KeyMsg{Type: tea.KeyDown})
	if a.listCursor != 1 {
		t.Fatalf("cursor after down = %d, want 1", a.listCursor)
	}
	if got := a.playlistListCursor(); got.ID != "p3" {
		t.Fatalf("cursor playlist = %q, want p3", got.ID)
	}
	cmd := a.handleSearchKey(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("Enter on filtered playlist returned nil command")
	}
	if a.activeOvl != overlayNone {
		t.Fatal("Enter did not close search overlay")
	}
	if a.depth != playlistDepthTracks {
		t.Fatalf("depth = %v, want tracks", a.depth)
	}
	if a.currentPlaylist().ID != "p3" {
		t.Fatalf("opened playlist = %q, want p3", a.currentPlaylist().ID)
	}
	if a.plListQuery != "" || a.plListFiltered != nil {
		t.Fatal("list filter not cleared after opening")
	}
	if a.searchInput.Value() != "" {
		t.Fatalf("search input = %q, want cleared", a.searchInput.Value())
	}
}

func TestPlaylistListSearchEscClearsAndRestoresCursor(t *testing.T) {
	a := newPlaylistListSearchApp()
	a.listCursor = 2 // Morning Mix
	a.openPlaylistListSearch(t)
	a.typePlaylistListQuery("night")
	if a.listCursor != 0 {
		t.Fatalf("cursor after query change = %d, want 0", a.listCursor)
	}
	action, ok := registry.Resolve([]Scope{scopeInputSearch, scopeGlobal}, tea.KeyMsg{Type: tea.KeyEsc}, a)
	if !ok || action != actionSearchCancel {
		t.Fatalf("esc resolved to %q ok=%v, want %q", action, ok, actionSearchCancel)
	}
	a.handleSearchKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayNone {
		t.Fatal("Esc did not close search")
	}
	if a.playlistListViewLen() != len(a.playlists) {
		t.Fatalf("view len after Esc = %d, want %d", a.playlistListViewLen(), len(a.playlists))
	}
	if a.listCursor != 2 {
		t.Fatalf("cursor after Esc = %d, want restored 2", a.listCursor)
	}
	if a.currentPlaylist().ID != "p2" {
		t.Fatalf("cursor playlist = %q, want p2", a.currentPlaylist().ID)
	}
	if a.plListQuery != "" || a.searchInput.Value() != "" {
		t.Fatal("filter or input not cleared by Esc")
	}
}

func TestPlaylistListSearchClearFilterAfterInputClosed(t *testing.T) {
	a := newPlaylistListSearchApp()
	a.openPlaylistListSearch(t)
	a.typePlaylistListQuery("night")
	// Close the input but keep the filter applied by blurring directly.
	a.activeOvl = overlayNone
	a.searchInput.Blur()
	if a.activeOvl == overlaySearch {
		t.Fatal("overlay still open")
	}
	action, ok := registry.Resolve([]Scope{scopePlaylistList, scopeGlobal}, tea.KeyMsg{Type: tea.KeyEsc}, a)
	if !ok || action != actionClearFilter {
		t.Fatalf("esc with list filter resolved to %q ok=%v, want %q", action, ok, actionClearFilter)
	}
	if cmd := a.handlePlaylistListKey(tea.KeyMsg{Type: tea.KeyEsc}); cmd != nil {
		// handlePlaylistListKey has no search-input scope; it resolves clear.
		_ = cmd
	}
	if a.plListQuery != "" || a.playlistListViewLen() != len(a.playlists) {
		t.Fatalf("filter not cleared: query=%q view=%d", a.plListQuery, a.playlistListViewLen())
	}
}

func TestPlaylistListSearchEscWithoutFilterIsNotClear(t *testing.T) {
	a := newPlaylistListSearchApp()
	action, ok := registry.Resolve([]Scope{scopePlaylistList, scopeGlobal}, tea.KeyMsg{Type: tea.KeyEsc}, a)
	if ok && action == actionClearFilter {
		t.Fatal("esc without filter resolved to clear_filter")
	}
}

func TestPlaylistListSearchEmptyStateAndChip(t *testing.T) {
	a := newPlaylistListSearchApp()
	a.openPlaylistListSearch(t)
	a.typePlaylistListQuery("zzz")
	if a.playlistListViewLen() != 0 {
		t.Fatalf("no-match view len = %d, want 0", a.playlistListViewLen())
	}
	out := a.View()
	if !strings.Contains(out, "zzz") {
		t.Fatalf("empty state missing query:\n%s", out)
	}
	if !strings.Contains(out, T("search_clear_hint")) {
		t.Fatalf("empty state missing clear hint:\n%s", out)
	}
	if strings.Contains(out, "\x1b[") {
		t.Fatal("Ascii output contains SGR escapes")
	}

	b := newPlaylistListSearchApp()
	b.openPlaylistListSearch(t)
	b.typePlaylistListQuery("night")
	b.activeOvl = overlayNone
	b.searchInput.Blur()
	out = b.View()
	if !strings.Contains(out, "night") {
		t.Fatalf("filter chip missing query:\n%s", out)
	}
	if !strings.Contains(out, T("search_filter_active")[:strings.Index(T("search_filter_active"), "%")]) {
		t.Fatalf("filter chip label missing:\n%s", out)
	}
	if strings.Contains(out, "\x1b[") {
		t.Fatal("Ascii output with chip contains SGR escapes")
	}
}

func TestPlaylistListSearchSearchHeaderRendersInput(t *testing.T) {
	a := newPlaylistListSearchApp()
	a.openPlaylistListSearch(t)
	a.typePlaylistListQuery("night")
	out := a.View()
	if !strings.Contains(out, "night") {
		t.Fatalf("search header does not show query:\n%s", out)
	}
	if !strings.Contains(out, "Night Drive") {
		t.Fatalf("filtered rows missing Night Drive:\n%s", out)
	}
	if strings.Contains(out, "Morning Mix") {
		t.Fatalf("filtered rows still show non-matching Morning Mix:\n%s", out)
	}
}

func TestPlaylistListSearchKeepsSelectionOnQueryRefine(t *testing.T) {
	a := newPlaylistListSearchApp()
	a.openPlaylistListSearch(t)
	a.typePlaylistListQuery("night")
	a.listCursor = 1 // Night Owl
	a.typePlaylistListQuery("night o")
	if a.playlistListViewLen() != 1 || a.listCursor != 0 {
		t.Fatalf("refined view len=%d cursor=%d, want 1/0", a.playlistListViewLen(), a.listCursor)
	}
	if got := a.playlistListAt(a.listCursor); got.ID != "p3" {
		t.Fatalf("refined selection = %q, want p3", got.ID)
	}
	// Clearing the query restores the real index of the selected playlist.
	a.typePlaylistListQuery("")
	if a.listCursor != 3 {
		t.Fatalf("cursor after clearing query = %d, want real index 3", a.listCursor)
	}
	if a.currentPlaylist().ID != "p3" {
		t.Fatalf("current playlist after clear = %q, want p3", a.currentPlaylist().ID)
	}
}

func TestPlaylistListSearchRefreshSyncsFilter(t *testing.T) {
	a := newPlaylistListSearchApp()
	a.openPlaylistListSearch(t)
	a.typePlaylistListQuery("night")
	a.listCursor = 1 // Night Owl (real index 3)
	a.Update(playlistsLoadedMsg{playlists: []store.Playlist{
		{ID: store.FavoritesPlaylistID, Name: "Favorites", TrackCount: 3},
		{ID: "p2", Name: "Morning Mix", TrackCount: 2},
		{ID: "p3", Name: "Night Owl Renamed", TrackCount: 7},
		{ID: "p4", Name: "Night Train", TrackCount: 1},
	}})
	if a.playlistListViewLen() != 2 {
		t.Fatalf("filtered view len after reload = %d, want 2", a.playlistListViewLen())
	}
	if got := a.playlistListAt(a.listCursor); got.ID != "p3" {
		t.Fatalf("selection after reload = %q, want p3", got.ID)
	}
	// Renaming the selected playlist away drops it from the filter and clamps.
	a.Update(playlistsLoadedMsg{playlists: []store.Playlist{
		{ID: "p2", Name: "Morning Mix", TrackCount: 2},
		{ID: "p3", Name: "Day Owl", TrackCount: 7},
	}})
	if a.playlistListViewLen() != 0 {
		t.Fatalf("view len after rename = %d, want 0", a.playlistListViewLen())
	}
	if a.listCursor != 0 {
		t.Fatalf("cursor after rename = %d, want clamped 0", a.listCursor)
	}
}

func TestPlaylistListSearchFavoritesLocalisedName(t *testing.T) {
	a := newPlaylistListSearchApp()
	a.openPlaylistListSearch(t)
	favName := strings.ToLower(T("playlist_favorites_name"))
	a.typePlaylistListQuery(favName)
	found := false
	for i := 0; i < a.playlistListViewLen(); i++ {
		if a.playlistListAt(i).ID == store.FavoritesPlaylistID {
			found = true
		}
	}
	if !found {
		t.Fatalf("favorites not matched by localised name %q (len=%d)", favName, a.playlistListViewLen())
	}
}

func TestPlaylistListSearchLeavingTabClearsFilter(t *testing.T) {
	a := newPlaylistListSearchApp()
	a.openPlaylistListSearch(t)
	a.typePlaylistListQuery("night")
	a.activeOvl = overlayNone
	a.searchInput.Blur()
	a.switchTab()
	if a.plListQuery != "" || a.plListFiltered != nil {
		t.Fatal("leaving playlist tab left list filter active")
	}
	if a.searchInput.Value() != "" {
		t.Fatalf("input after tab switch = %q, want empty", a.searchInput.Value())
	}
}

func TestPlaylistListSearchTriggersInputFilterInUpdate(t *testing.T) {
	a := newPlaylistListSearchApp()
	a.openPlaylistListSearch(t)
	for _, r := range "nigh" {
		a.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if a.searchInput.Value() != "nigh" {
		t.Fatalf("input = %q, want nigh", a.searchInput.Value())
	}
	if a.playlistListViewLen() != 2 {
		t.Fatalf("view len = %d, want 2 (Night Drive, Night Owl)", a.playlistListViewLen())
	}
}

func TestPlaylistListSearchFooterShowsSearchKey(t *testing.T) {
	a := newPlaylistListSearchApp()
	out := a.View()
	if !strings.Contains(out, "/") {
		t.Fatalf("footer missing search key:\n%s", out)
	}
	if !strings.Contains(out, T("hint_search")) {
		t.Fatalf("footer missing search label:\n%s", out)
	}
}

func TestPlaylistListSearchMultiTokenAndPhrase(t *testing.T) {
	a := newPlaylistListSearchApp()
	a.openPlaylistListSearch(t)
	for _, tc := range []struct {
		query string
		want  []string
	}{
		{"night owl", []string{"p3"}},
		{"owl night", []string{"p3"}},
		{"night drive", []string{"p1"}},
		{"night mix", nil},
		{`"night drive"`, []string{"p1"}},
		{`"drive night"`, nil},
		{"  ", []string{store.FavoritesPlaylistID, "p1", "p2", "p3"}},
	} {
		a.typePlaylistListQuery(tc.query)
		var got []string
		for i := 0; i < a.playlistListViewLen(); i++ {
			got = append(got, a.playlistListAt(i).ID)
		}
		if strings.Join(got, ",") != strings.Join(tc.want, ",") {
			t.Errorf("query %q -> %v, want %v", tc.query, got, tc.want)
		}
	}
	// The matched playlist name matches case-insensitively too.
	if !playlistNameMatches("Night Drive", "NIGHT") || playlistNameMatches("Night Drive", "NIGHT OWL") {
		t.Error("playlistNameMatches case-insensitive AND semantics broken")
	}
	// Known field prefixes are stripped to their stem and phrases stay whole.
	if !playlistNameMatches("Night Drive", "s:night") || !playlistNameMatches("Night Drive", `t:"night drive"`) || playlistNameMatches("Night Drive", `"drive night"`) {
		t.Error("playlistNameMatches prefix/phrase semantics broken")
	}
}
