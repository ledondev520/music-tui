package tui

import (
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func playlistShufflePlayApp(t *testing.T) (*App, *store.Store, store.Playlist) {
	t.Helper()
	a, st := sortPlaylistTestApp(t)
	pl := a.currentPlaylist()
	return a, st, pl
}

func TestPlaylistShufflePlayUsesRandomOrderWithoutPersisting(t *testing.T) {
	a, st, pl := playlistShufflePlayApp(t)
	// Deterministic rand: always pick index 0 -> full reverse rotation.
	oldRand := playlistShuffleRand
	t.Cleanup(func() { playlistShuffleRand = oldRand })
	playlistShuffleRand = func(int) int { return 0 }

	a.listCursor = 1 // Mix playlist in the list
	cmd := a.handlePlaylistListKey(runeMsg("S"))
	if cmd == nil {
		t.Fatal("S returned nil command")
	}
	msg, ok := cmd().(playlistPlayMsg)
	if !ok {
		t.Fatalf("cmd msg = %T, want playlistPlayMsg", cmd())
	}
	if msg.err != nil {
		t.Fatalf("play msg err = %v", msg.err)
	}
	if msg.startPos != 0 {
		t.Fatalf("startPos = %d, want 0", msg.startPos)
	}
	if len(msg.tracks) != 4 {
		t.Fatalf("tracks = %d, want 4", len(msg.tracks))
	}
	// Original persisted order is the playlist creation order (library order
	// for the added tracks); the shuffled order differs and is deterministic.
	stored, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	orig := make(map[string]bool, len(stored))
	for _, tr := range stored {
		orig[tr.ID] = true
	}
	for _, tr := range msg.tracks {
		if !orig[tr.ID] {
			t.Fatalf("unexpected track %q in shuffled play list", tr.ID)
		}
	}
	firstShuffle := playlistIDs(msg.tracks)
	// A second call with the same rand produces the same order (pure copy).
	msg2, ok := a.handlePlaylistListKey(runeMsg("S"))().(playlistPlayMsg)
	if !ok || playlistIDs(msg2.tracks) != firstShuffle {
		t.Fatalf("second shuffle order = %v, want %s", msg2.tracks, firstShuffle)
	}
	// Persisted order untouched.
	after, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if playlistIDs(after) != playlistIDs(stored) {
		t.Fatalf("persisted order changed: %s -> %s", playlistIDs(stored), playlistIDs(after))
	}
}

func TestPlaylistShufflePlayEmptyPlaylistErrors(t *testing.T) {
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
	msg, ok := a.handlePlaylistListKey(runeMsg("S"))().(playlistPlayMsg)
	if !ok || msg.err == nil || !strings.Contains(msg.err.Error(), T("playlist_tracks_empty")) {
		t.Fatalf("empty playlist msg = %#v, want playlistPlayMsg error", msg)
	}
	// Favorites entry (first row) with no store tracks is empty too.
	a.listCursor = 0
	msg, ok = a.handlePlaylistListKey(runeMsg("S"))().(playlistPlayMsg)
	if !ok || msg.err == nil {
		t.Fatalf("empty favorites msg = %#v, want playlistPlayMsg error", msg)
	}
}

func TestPlaylistShufflePlayResolvesAction(t *testing.T) {
	a := testApp()
	if got, ok := registry.Resolve([]Scope{scopePlaylistList}, runeMsg("S"), a); !ok || got != actionPlaylistShufflePlay {
		t.Fatalf("S in playlist list resolved to %q ok=%v", got, ok)
	}
	if got, ok := registry.Resolve([]Scope{scopePlaylistTracks}, runeMsg("S"), a); !ok || got != actionPlaylistShuffle {
		t.Fatalf("S in playlist tracks resolved to %q ok=%v", got, ok)
	}
	var _ = library.Track{}
}
