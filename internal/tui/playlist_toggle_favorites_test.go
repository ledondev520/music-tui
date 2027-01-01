package tui

import (
	"fmt"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func TestPlaylistListLTogglesFavorites(t *testing.T) {
	a, st := sortPlaylistTestApp(t)
	// Select the Mix playlist (listCursor 1 in sortPlaylistTestApp is Mix? use
	// the second row and resolve its tracks).
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.listCursor = 1
	pl := a.currentPlaylist()
	if pl.ID == "" || pl.ID == store.FavoritesPlaylistID {
		t.Fatalf("selected playlist = %+v, want a user playlist", pl)
	}
	want, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(want) < 2 {
		t.Fatalf("fixture playlist has %d tracks, want >= 2", len(want))
	}
	// First press adds every track.
	cmd := a.handleKey(runeMsg("L"))
	if cmd == nil {
		t.Fatal("L returned nil command")
	}
	msg, ok := cmd().(favoritesGroupChangedMsg)
	if !ok {
		t.Fatalf("L msg = %T, want favoritesGroupChangedMsg", cmd())
	}
	if !msg.favorite || msg.changed != len(want) || msg.label != fmt.Sprintf("Favorited %d tracks", len(want)) {
		t.Fatalf("add msg = %+v, want favorited %d tracks", msg, len(want))
	}
	if _, c2 := a.Update(msg); c2 == nil {
		t.Fatal("favoritesGroupChangedMsg in playlist tab did not reload the playlist list")
	}
	in, err := st.IsTrackInPlaylist(store.FavoritesPlaylistID, want[0].ID)
	if err != nil || !in {
		t.Fatalf("first track not favorited after L: in=%v err=%v", in, err)
	}
	// Second press removes every track (all are favorited now).
	cmd = a.handleKey(runeMsg("L"))
	msg, ok = cmd().(favoritesGroupChangedMsg)
	if !ok {
		t.Fatalf("second L msg = %T", cmd())
	}
	if msg.favorite || msg.changed != len(want) || msg.label != fmt.Sprintf("Unfavorited %d tracks", len(want)) {
		t.Fatalf("remove msg = %+v, want unfavorited %d tracks", msg, len(want))
	}
	in, err = st.IsTrackInPlaylist(store.FavoritesPlaylistID, want[0].ID)
	if err != nil || in {
		t.Fatalf("first track still favorited after second L: in=%v err=%v", in, err)
	}
	// Playlist order is untouched.
	got, err := st.GetPlaylistTracks(pl.ID)
	if err != nil || len(got) != len(want) || got[0].ID != want[0].ID || got[len(got)-1].ID != want[len(want)-1].ID {
		t.Fatalf("playlist changed: got %d tracks err=%v", len(got), err)
	}
}

func TestPlaylistListLTogglePartialUnfavorite(t *testing.T) {
	a, st := sortPlaylistTestApp(t)
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.listCursor = 1
	pl := a.currentPlaylist()
	want, err := st.GetPlaylistTracks(pl.ID)
	if err != nil || len(want) < 2 {
		t.Fatalf("fixture tracks=%d err=%v", len(want), err)
	}
	// Pre-favorite only the first track: L must remove it and leave the others
	// unfavorited (any-favorited => remove every favorited member).
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, want[0].ID, 0); err != nil {
		t.Fatal(err)
	}
	msg, ok := a.handleKey(runeMsg("L"))().(favoritesGroupChangedMsg)
	if !ok {
		t.Fatal("L did not produce favoritesGroupChangedMsg")
	}
	if msg.favorite || msg.changed != 1 || msg.label != "Unfavorited 1 tracks" {
		t.Fatalf("msg = %+v, want unfavorited 1 tracks", msg)
	}
	for _, tr := range want {
		if in, _ := st.IsTrackInPlaylist(store.FavoritesPlaylistID, tr.ID); in {
			t.Fatalf("track %s still favorited", tr.ID)
		}
	}
}

func TestPlaylistListLEmptyPlaylistNoop(t *testing.T) {
	st := openActionTestStore(t)
	empty, err := st.CreatePlaylist("Empty")
	if err != nil {
		t.Fatal(err)
	}
	a := testApp()
	a.st = st
	a.W, a.H = 120, 30
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.playlists = []store.Playlist{{ID: store.FavoritesPlaylistID, Name: "Favorites"}, empty}
	a.listCursor = 1
	msg, ok := a.handleKey(runeMsg("L"))().(favoritesGroupChangedMsg)
	if !ok {
		t.Fatal("L did not produce favoritesGroupChangedMsg")
	}
	if msg.changed != 0 || msg.label != "" || len(msg.ids) != 0 {
		t.Fatalf("empty msg = %+v, want zero-value no-op", msg)
	}
}

func TestPlaylistTracksLStaysSingleTrack(t *testing.T) {
	a, st := sortPlaylistTestApp(t)
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	a.trackCursor = 0
	if len(a.plTracks) == 0 {
		// Load tracks for the current playlist when the fixture left them empty.
		a.listCursor = 1
		pl := a.currentPlaylist()
		tracks, err := st.GetPlaylistTracks(pl.ID)
		if err != nil || len(tracks) < 2 {
			t.Fatalf("load playlist tracks: n=%d err=%v", len(tracks), err)
		}
		a.plTracks = tracks
	}
	target := a.plTracks[0]
	msg, ok := a.handleKey(runeMsg("L"))().(favoriteChangedMsg)
	if !ok {
		t.Fatal("playlist tracks L should keep single-track favoriteChangedMsg")
	}
	if msg.trackID != target.ID || !msg.isFavorite {
		t.Fatalf("msg = %+v, want favorite for %s", msg, target.ID)
	}
	if n, _ := st.PlaylistTrackCount(store.FavoritesPlaylistID); n != 1 {
		t.Fatalf("favorites count = %d, want 1 (single track only)", n)
	}
}
