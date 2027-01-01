package tui

import (
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func reorderTestApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	st := openActionTestStore(t)
	for _, id := range []string{"t1", "t2"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/m/" + id + ".mp3", Title: id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"Alpha", "Bravo", "Charlie"} {
		if _, err := st.CreatePlaylist(name); err != nil {
			t.Fatal(err)
		}
	}
	a := testApp()
	a.st = st
	a.W, a.H = 120, 30
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	msg := a.cmdLoadPlaylists()().(playlistsLoadedMsg)
	a.Update(msg)
	if a.playlistListViewLen() != 4 {
		t.Fatalf("playlists = %d, want 4 (Favorites + 3)", a.playlistListViewLen())
	}
	return a, st
}

func listNames(a *App) []string {
	names := make([]string, 0, len(a.playlists))
	for _, p := range a.playlists {
		names = append(names, a.playlistDisplayName(p))
	}
	return names
}

func TestPlaylistListReorderKeysMoveCursor(t *testing.T) {
	a, st := reorderTestApp(t)
	// Cursor starts on Favorites (index 0). Move to Bravo (index 2) and press J.
	a.listCursor = 2
	if a.currentPlaylist().Name != "Bravo" {
		t.Fatalf("setup cursor on %q, want Bravo", a.currentPlaylist().Name)
	}
	cmd := a.handlePlaylistListKey(runeMsg("J"))
	if cmd == nil {
		t.Fatal("J on a movable playlist returned no command")
	}
	a.Update(cmd())
	if got := listNames(a); strings.Join(got, ",") != "Favorites,Alpha,Charlie,Bravo" {
		t.Fatalf("after J = %v", got)
	}
	if a.currentPlaylist().Name != "Bravo" {
		t.Fatalf("cursor after J on %q, want Bravo", a.currentPlaylist().Name)
	}
	// Press K twice: Bravo moves back to its original spot and the cursor follows.
	cmd = a.handlePlaylistListKey(runeMsg("K"))
	if cmd == nil {
		t.Fatal("K returned no command")
	}
	a.Update(cmd())
	if got := listNames(a); strings.Join(got, ",") != "Favorites,Alpha,Bravo,Charlie" {
		t.Fatalf("after K = %v", got)
	}
	if a.currentPlaylist().Name != "Bravo" {
		t.Fatalf("cursor after K on %q, want Bravo", a.currentPlaylist().Name)
	}
	// Persisted in the store.
	pls, err := st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	if pls[1].Name != "Alpha" || pls[2].Name != "Bravo" || pls[3].Name != "Charlie" {
		t.Fatalf("store order = %v %v %v", pls[1].Name, pls[2].Name, pls[3].Name)
	}
}

func TestPlaylistListReorderFavoritesAndBoundsNoOp(t *testing.T) {
	a, _ := reorderTestApp(t)
	// Favorites is fixed: J / K return no command and do not move.
	a.listCursor = 0
	if cmd := a.handlePlaylistListKey(runeMsg("J")); cmd != nil {
		t.Fatal("J on Favorites returned a command")
	}
	if cmd := a.handlePlaylistListKey(runeMsg("K")); cmd != nil {
		t.Fatal("K on Favorites returned a command")
	}
	if got := listNames(a); strings.Join(got, ",") != "Favorites,Alpha,Bravo,Charlie" {
		t.Fatalf("after favorites keys = %v", got)
	}
	// First after Favorites cannot move up; last cannot move down; cursor stays.
	a.listCursor = 1
	a.Update(a.handlePlaylistListKey(runeMsg("K"))())
	a.listCursor = 3
	a.Update(a.handlePlaylistListKey(runeMsg("J"))())
	if got := listNames(a); strings.Join(got, ",") != "Favorites,Alpha,Bravo,Charlie" {
		t.Fatalf("after boundary keys = %v", got)
	}
	if a.listCursor != 3 || a.currentPlaylist().Name != "Charlie" {
		t.Fatalf("cursor after boundary = %d %q", a.listCursor, a.currentPlaylist().Name)
	}
}

func TestPlaylistListReorderUnderFilter(t *testing.T) {
	a := newPlaylistListSearchApp()
	a.openPlaylistListSearch(t)
	a.typePlaylistListQuery("night")
	// Filtered rows are Night Drive (p1) then Night Owl (p3); cursor on p1.
	if a.playlistListViewLen() != 2 || a.currentPlaylist().ID != "p1" {
		t.Fatalf("filter view=%d cursor=%q", a.playlistListViewLen(), a.currentPlaylist().ID)
	}
	// Move p1 down: real list becomes Favorites, Morning Mix, Night Drive, Night Owl.
	a.applyPlaylistReorderForTest([]store.Playlist{
		{ID: store.FavoritesPlaylistID, Name: "Favorites", TrackCount: 3},
		{ID: "p2", Name: "Morning Mix", TrackCount: 2},
		{ID: "p1", Name: "Night Drive", TrackCount: 5},
		{ID: "p3", Name: "Night Owl", TrackCount: 7},
	}, "p1")
	if got := listNames(a); strings.Join(got, ",") != "Favorites,Morning Mix,Night Drive,Night Owl" {
		t.Fatalf("after filtered move = %v", got)
	}
	if a.playlistListViewLen() != 2 || a.currentPlaylist().ID != "p1" {
		t.Fatalf("filter state after move view=%d cursor=%q", a.playlistListViewLen(), a.currentPlaylist().ID)
	}
}

func TestPlaylistListReorderKeymapAndHelp(t *testing.T) {
	a, _ := reorderTestApp(t)
	scopes := a.activeScopes()
	if got, ok := registry.Resolve(scopes, runeMsg("J"), a); !ok || got != actionPlaylistListMoveDown {
		t.Fatalf("J in playlist list resolved to %q, want %s", got, actionPlaylistListMoveDown)
	}
	if got, ok := registry.Resolve(scopes, runeMsg("K"), a); !ok || got != actionPlaylistListMoveUp {
		t.Fatalf("K in playlist list resolved to %q, want %s", got, actionPlaylistListMoveUp)
	}
	// Help overlay lists both descriptions without raw keys.  The playlist list
	// context section grew with the bulk-favorite toggle, so use a tall window
	// to keep the whole current-context section visible.
	a.H = 60
	out := auditANSI.ReplaceAllString(a.renderHelpOverlay(), "")
	if !strings.Contains(out, "Move playlist down") || !strings.Contains(out, "Move playlist up") {
		t.Fatalf("help overlay missing playlist move descriptions:\n%s", out)
	}
	// Playlist track level keeps the track-move semantics on J/K.
	a.depth = playlistDepthTracks
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("J"), a); !ok || got != actionPlaylistMoveDown {
		t.Fatalf("J in playlist tracks resolved to %q, want %s", got, actionPlaylistMoveDown)
	}
}

func TestPlaylistListReorderNilStoreSafe(t *testing.T) {
	a := testApp()
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	if msg, ok := a.cmdMovePlaylist("x", 1)().(playlistsLoadedMsg); !ok || msg.err != nil {
		t.Fatalf("nil store move = %+v", msg)
	}
}

// applyPlaylistReorderForTest mimics the playlistsLoadedMsg handler for a
// reorder without a database: replace the list and refocus the moved playlist.
func (a *App) applyPlaylistReorderForTest(pls []store.Playlist, focusID string) {
	a.Update(playlistsLoadedMsg{playlists: pls, focusPlaylistID: focusID})
}
