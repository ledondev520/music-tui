package tui

import (
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func playlistRemoveBelowApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	st := openActionTestStore(t)
	tracks := []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "Alpha", Artist: "X", Album: "A"},
		{ID: "b", Path: "/m/b.mp3", Title: "Beta", Artist: "Y", Album: "A"},
		{ID: "c", Path: "/m/c.mp3", Title: "Gamma", Artist: "Z", Album: "A"},
		{ID: "d", Path: "/m/d.mp3", Title: "Delta", Artist: "W", Album: "A"},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	for i := range tracks {
		if err := st.AddTrackToPlaylist(pl.ID, tracks[i].ID, i); err != nil {
			t.Fatal(err)
		}
	}
	a := testApp(tracks...)
	a.st = st
	a.W, a.H = 100, 30
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	a.playlists = []store.Playlist{{ID: store.FavoritesPlaylistID, Name: "Favorites"}, pl}
	a.plTracks = append([]library.Track(nil), tracks...)
	a.listCursor = 1
	a.trackCursor = 1
	return a, st
}

func TestPlaylistRemoveBelowAndUndo(t *testing.T) {
	SetLang(LangEN)
	defer SetLang(LangEN)
	a, st := playlistRemoveBelowApp(t)
	pl := a.currentPlaylist()
	runPlaylistKey(t, a, "X")
	if got := playlistIDs(a.plTracks); got != "a,b" {
		t.Fatalf("after X = %s, want a,b", got)
	}
	if a.statusMsg != "Removed 2 tracks from Road" {
		t.Fatalf("status = %q", a.statusMsg)
	}
	if a.undoRemove == nil || a.undoRemove.kind != undoKindTrim {
		t.Fatalf("undo snapshot = %#v", a.undoRemove)
	}
	stored, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := playlistIDs(stored); got != "a,b" {
		t.Fatalf("stored after X = %s", got)
	}
	runPlaylistKey(t, a, "u")
	if got := playlistIDs(a.plTracks); got != "a,b,c,d" {
		t.Fatalf("after undo = %s", got)
	}
	if a.statusMsg != T("playlist_order_restored") {
		t.Fatalf("undo status = %q", a.statusMsg)
	}
	if a.trackCursor != 1 {
		t.Fatalf("cursor after undo = %d, want 1", a.trackCursor)
	}
	stored, _ = st.GetPlaylistTracks(pl.ID)
	if got := playlistIDs(stored); got != "a,b,c,d" {
		t.Fatalf("stored after undo = %s", got)
	}
}

func TestPlaylistRemoveBelowFilteredAndExpired(t *testing.T) {
	SetLang(LangEN)
	a, _ := playlistRemoveBelowApp(t)
	// Filter keeps Gamma in the view; Gamma is real index 2, so pressing X
	// removes the tracks after Gamma (Delta) from the full playlist.
	a.searchInput.SetValue("gamma")
	a.applyPlaylistFilter()
	if a.playlistViewLen() != 1 {
		t.Fatalf("filtered view len = %d, want 1", a.playlistViewLen())
	}
	a.trackCursor = 0
	runPlaylistKey(t, a, "X")
	if got := playlistIDs(a.plTracks); got != "a,b,c" {
		t.Fatalf("after filtered X = %s, want a,b,c", got)
	}
	if a.plFiltered != nil {
		t.Fatal("filter not cleared after X")
	}
	// Undo must fail once the playlist changed after the trim.
	a.plTracks = []library.Track{{ID: "a", Title: "Alpha"}}
	runPlaylistKey(t, a, "u")
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("status = %q, want undo_expired", a.statusMsg)
	}
	// Expired snapshot is rejected.
	a2, _ := playlistRemoveBelowApp(t)
	runPlaylistKey(t, a2, "X")
	a2.undoRemove.expiresAt = time.Now().Add(-time.Second)
	runPlaylistKey(t, a2, "u")
	if a2.statusMsg != T("undo_expired") || len(a2.plTracks) != 2 {
		t.Fatalf("expired undo: status=%q tracks=%v", a2.statusMsg, a2.plTracks)
	}
	// Empty playlist is a no-op.
	a3, _ := playlistRemoveBelowApp(t)
	a3.plTracks = nil
	a3.statusMsg = ""
	runPlaylistKey(t, a3, "X")
	if a3.statusMsg != "" || a3.undoRemove != nil {
		t.Fatalf("empty X: status=%q undo=%#v", a3.statusMsg, a3.undoRemove)
	}
}

func TestStoreTrimPlaylistFrom(t *testing.T) {
	_, st := playlistRemoveBelowApp(t)
	pls, err := st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	var road string
	for _, p := range pls {
		if p.Name == "Road" {
			road = p.ID
		}
	}
	n, err := st.TrimPlaylistFrom(road, 5)
	if err != nil || n != 0 {
		t.Fatalf("beyond end: n=%d err=%v", n, err)
	}
	n, err = st.TrimPlaylistFrom(road, 2)
	if err != nil || n != 2 {
		t.Fatalf("trim: n=%d err=%v", n, err)
	}
	got, _ := st.GetPlaylistTracks(road)
	if playlistIDs(got) != "a,b" {
		t.Fatalf("after trim = %s", playlistIDs(got))
	}
}
