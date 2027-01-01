package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func favoritesOnlyApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	restoreLangIcons(t)
	SetLang(LangEN)
	st := openActionTestStore(t)
	tracks := []library.Track{
		{ID: "t1", Path: "/m/1.mp3", Title: "Alpha Song", Artist: "A", Album: "First", Duration: 2 * time.Minute},
		{ID: "t2", Path: "/m/2.mp3", Title: "Beta Song", Artist: "B", Album: "Second", Duration: 3 * time.Minute},
		{ID: "t3", Path: "/m/3.mp3", Title: "Gamma Song", Artist: "A", Album: "First", Duration: 4 * time.Minute},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "t1", 0); err != nil {
		t.Fatal(err)
	}
	a := testApp(tracks...)
	a.st = st
	a.W, a.H = 100, 24
	a.activeTab = tabLocal
	a.view = libraryViewTracks
	a.searchInput.SetValue("")
	a.applyFilter()
	// Load the favorites set synchronously.
	msg := a.cmdLoadFavoritesSet()()
	if m, ok := msg.(favoritesSetLoadedMsg); ok && m.ids != nil {
		_, _ = a.Update(m)
	}
	return a, st
}

func filteredIDs(a *App) []string {
	out := make([]string, 0, a.filteredLen())
	for i := 0; i < a.filteredLen(); i++ {
		out = append(out, a.filteredTrack(i).ID)
	}
	return out
}

func TestFavoritesOnlyTogglePersistAndRestore(t *testing.T) {
	a, st := favoritesOnlyApp(t)
	if got := filteredIDs(a); strings.Join(got, ",") != "t1,t2,t3" {
		t.Fatalf("initial = %v", got)
	}
	a.handleKey(runeMsg("F"))
	if !a.favoritesOnly {
		t.Fatal("F did not enable favorites-only")
	}
	if got := filteredIDs(a); strings.Join(got, ",") != "t1" {
		t.Fatalf("filtered = %v", got)
	}
	if raw, _ := st.GetSetting(store.KeyFavoritesOnly); raw != store.ValFavoritesOnlyYes {
		t.Fatalf("setting = %q", raw)
	}
	if a.statusMsg != T("favorites_only_on") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	out := auditANSI.ReplaceAllString(a.View(), "")
	if !strings.Contains(out, T("favorites_only_chip")) {
		t.Fatalf("header missing favorites chip:\n%s", out)
	}
	a.handleKey(runeMsg("F"))
	if a.favoritesOnly {
		t.Fatal("F did not disable favorites-only")
	}
	if got := filteredIDs(a); strings.Join(got, ",") != "t1,t2,t3" {
		t.Fatalf("restored = %v", got)
	}
	if raw, _ := st.GetSetting(store.KeyFavoritesOnly); raw != store.ValFavoritesOnlyNo {
		t.Fatalf("setting after off = %q", raw)
	}
	if a.statusMsg != T("favorites_only_off") {
		t.Fatalf("status off = %q", a.statusMsg)
	}
	// Persisted state restores at startup.
	if err := st.SetSetting(store.KeyFavoritesOnly, store.ValFavoritesOnlyYes); err != nil {
		t.Fatal(err)
	}
	prefs := restorePreferences(st)
	if !prefs.favoritesOnly {
		t.Fatal("restorePreferences did not read favorites_only")
	}
	if err := st.SetSetting(store.KeyFavoritesOnly, "bogus"); err != nil {
		t.Fatal(err)
	}
	if restorePreferences(st).favoritesOnly {
		t.Fatal("invalid favorites_only should default off")
	}
}

func TestFavoritesOnlyGroupsDrilldownAndEsc(t *testing.T) {
	a, _ := favoritesOnlyApp(t)
	a.view = libraryViewAlbums
	a.groupCursor = 0
	a.handleKey(runeMsg("F"))
	groups := a.activeGroups()
	if len(groups) != 1 || groups[0].Title != "First" || len(groups[0].IDs) != 1 {
		t.Fatalf("groups = %+v", groups)
	}
	out := auditANSI.ReplaceAllString(a.View(), "")
	if !strings.Contains(out, T("favorites_only_chip")) {
		t.Fatalf("group header missing favorites chip:\n%s", out)
	}
	// Drilled-down track list also filters.
	a.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.drilldown == nil {
		t.Fatal("enter did not drill down")
	}
	if got := filteredIDs(a); strings.Join(got, ",") != "t1" {
		t.Fatalf("drilldown filtered = %v", got)
	}
	// Esc clears the favorites-only filter instead of leaving entirely.
	a.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.favoritesOnly {
		t.Fatal("Esc did not clear favorites-only")
	}
	if got := filteredIDs(a); strings.Join(got, ",") != "t1,t3" {
		t.Fatalf("drilldown restored = %v", got)
	}
}

func TestFavoritesOnlyReactsToLikeChanges(t *testing.T) {
	a, _ := favoritesOnlyApp(t)
	a.cursorPos = 1 // t2
	a.handleKey(runeMsg("F"))
	if got := filteredIDs(a); strings.Join(got, ",") != "t1" {
		t.Fatalf("before like = %v", got)
	}
	// Liking t2 while the filter is on adds it back.
	_, _ = a.Update(favoriteChangedMsg{trackID: "t2", trackTitle: "Beta Song", isFavorite: true})
	if got := filteredIDs(a); strings.Join(got, ",") != "t1,t2" {
		t.Fatalf("after like = %v", got)
	}
	// Group unlike removes them again.
	_, _ = a.Update(favoritesGroupChangedMsg{ids: []string{"t1", "t2"}, favorite: false})
	if got := filteredIDs(a); len(got) != 0 {
		t.Fatalf("after unlike = %v", got)
	}
}

func TestFavoritesOnlyScopeAndKeymap(t *testing.T) {
	a, _ := favoritesOnlyApp(t)
	for _, scopes := range [][]Scope{
		{scopeLocalTracks, scopeTracklist, scopeGlobal},
		{scopeGroup, scopeLocalGroups, scopeGlobal},
	} {
		if got, ok := registry.Resolve(scopes, runeMsg("F"), a); !ok || got != actionFavoritesOnly {
			t.Fatalf("%v resolved F to %q ok=%v", scopes, got, ok)
		}
	}
	if got, ok := registry.Resolve([]Scope{scopePlaylistTracks, scopeTracklist, scopeGlobal}, runeMsg("F"), a); !ok || got != actionFavoritesOnly {
		t.Fatalf("playlist tracks resolved F to %q ok=%v", got, ok)
	}
	if got, ok := registry.Resolve([]Scope{scopePlaylistList, scopeGlobal}, runeMsg("F"), a); ok && got == actionFavoritesOnly {
		t.Fatal("playlist list resolved F to favorites-only")
	}
	// Playlist scope toggles its own session-only filter without touching the
	// Local library favorites-only state.
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	a.favoritesOnly = false
	a.plFavoritesOnly = false
	a.handleSharedTrackListAction(a.playlistTrackCtx(), actionFavoritesOnly, runeMsg("F"))
	if a.favoritesOnly || !a.plFavoritesOnly {
		t.Fatalf("playlist scope toggle: local=%v playlist=%v", a.favoritesOnly, a.plFavoritesOnly)
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, T("action_favorites_only")) {
		t.Fatal("README key table missing favorites-only action")
	}
}
