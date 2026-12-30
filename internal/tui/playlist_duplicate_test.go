package tui

import (
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func duplicateTestApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	st := openActionTestStore(t)
	for _, id := range []string{"t1", "t2", "t3"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/m/" + id + ".mp3", Title: id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	src, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"t2", "t1", "t3"} {
		if err := st.AddTrackToPlaylist(src.ID, id, 0); err != nil {
			t.Fatal(err)
		}
	}
	a := testApp()
	a.st = st
	a.W, a.H = 120, 30
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.Update(a.cmdLoadPlaylists()())
	// Cursor on Road (index 1 after Favorites).
	a.listCursor = 1
	if a.currentPlaylist().Name != "Road" {
		t.Fatalf("setup cursor on %q, want Road", a.currentPlaylist().Name)
	}
	return a, st
}

func TestPlaylistDuplicateKeyCreatesAndFocusesCopy(t *testing.T) {
	a, st := duplicateTestApp(t)
	cmd := a.handlePlaylistListKey(runeMsg("y"))
	if cmd == nil {
		t.Fatal("y on playlist list returned nil command")
	}
	a.Update(cmd())
	if a.statusMsg != "Duplicated as Road (copy)" {
		t.Fatalf("status = %q, want duplicate notice", a.statusMsg)
	}
	if got := a.currentPlaylist().Name; got != "Road (copy)" {
		t.Fatalf("cursor after duplicate on %q, want Road (copy)", got)
	}
	if len(a.playlists) != 3 { // Favorites, Road, Road (copy)
		t.Fatalf("playlist count = %d, want 3", len(a.playlists))
	}
	// Copy carries the same order and count as the source.
	pls, _ := st.GetPlaylists()
	var copyID string
	for _, p := range pls {
		if p.Name == "Road (copy)" {
			copyID = p.ID
		}
	}
	if copyID == "" {
		t.Fatal("copy not persisted")
	}
	tracks, _ := st.GetPlaylistTracks(copyID)
	var ids []string
	for _, tr := range tracks {
		ids = append(ids, tr.ID)
	}
	if strings.Join(ids, ",") != "t2,t1,t3" {
		t.Fatalf("copy tracks = %v, want [t2 t1 t3]", ids)
	}
	// Duplicating the original again creates a numbered suffix; the cursor
	// moved to the first copy, so select the original (index 1).
	a.listCursor = 1
	cmd = a.handlePlaylistListKey(runeMsg("y"))
	a.Update(cmd())
	if a.currentPlaylist().Name != "Road (copy 2)" {
		t.Fatalf("second copy focused %q, want Road (copy 2)", a.currentPlaylist().Name)
	}
}

func TestPlaylistDuplicateFavoritesAllowed(t *testing.T) {
	a, st := duplicateTestApp(t)
	a.listCursor = 0 // Favorites
	if cmd := a.handlePlaylistListKey(runeMsg("y")); cmd == nil {
		t.Fatal("duplicating Favorites returned nil command")
	} else {
		a.Update(cmd())
	}
	if got := a.currentPlaylist().Name; got != "Favorites (copy)" {
		t.Fatalf("cursor after duplicating Favorites on %q, want Favorites (copy)", got)
	}
	pls, _ := st.GetPlaylists()
	if pls[0].ID != store.FavoritesPlaylistID {
		t.Fatal("Favorites is no longer first after duplicating it")
	}
}

func TestPlaylistDuplicateEmptyListNoOp(t *testing.T) {
	a := testApp()
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	if cmd := a.handlePlaylistListKey(runeMsg("y")); cmd != nil {
		t.Fatal("y on empty playlist list returned a command")
	}
}

func TestPlaylistDuplicateNilStoreSafe(t *testing.T) {
	a := testApp()
	if msg, ok := a.cmdDuplicatePlaylist("x")().(playlistsLoadedMsg); !ok || msg.err != nil {
		t.Fatalf("nil store duplicate = %+v", msg)
	}
}

func TestPlaylistDuplicateKeymapHelpAndReadme(t *testing.T) {
	a, _ := duplicateTestApp(t)
	scopes := a.activeScopes()
	if got, ok := registry.Resolve(scopes, runeMsg("y"), a); !ok || got != actionPlaylistDuplicate {
		t.Fatalf("y in playlist list resolved to %q, want %s", got, actionPlaylistDuplicate)
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Duplicate playlist") {
		t.Fatal("README key table missing Duplicate playlist")
	}
	// The playlist list help rows include the new action.
	found := false
	for _, bd := range registry.sortedBindings(scopePlaylistList, a) {
		if bd.Action == actionPlaylistDuplicate {
			found = true
		}
	}
	if !found {
		t.Fatal("playlist list scope missing playlist.duplicate")
	}
}
