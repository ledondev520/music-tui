package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
)

// reorderUndoApp builds an app over sortPlaylistTestApp's store with a fixed
// playlist order t1..t4 so assertions stay readable.
func reorderUndoApp(t *testing.T) *App {
	t.Helper()
	a, _ := sortPlaylistTestApp(t)
	a.plTracks = []library.Track{
		{ID: "t1", Title: "Zebra", Artist: "B", Album: "Beta"},
		{ID: "t2", Title: "apple", Artist: "A", Album: "Gamma"},
		{ID: "t3", Title: "Album", Artist: "A", Album: "Alpha"},
		{ID: "t4", Title: "middle", Artist: "C", Album: "Delta"},
	}
	oldRand := playlistShuffleRand
	t.Cleanup(func() { playlistShuffleRand = oldRand })
	return a
}

func runPlaylistKey(t *testing.T, a *App, key string) {
	t.Helper()
	cmd := a.handlePlaylistTracksKey(runeMsg(key))
	if cmd == nil {
		return
	}
	msg, ok := cmd().(playlistTracksLoadedMsg)
	if !ok {
		return
	}
	if _, err := a.Update(msg); err != nil {
		t.Fatalf("update %s: %v", key, err)
	}
}

func TestPlaylistSortUndoRestoresOrderCursorAndPersists(t *testing.T) {
	a := reorderUndoApp(t)
	pl := a.currentPlaylist()
	a.trackCursor = 2 // t3
	runPlaylistKey(t, a, "o")
	if got := playlistIDs(a.plTracks); got != "t3,t2,t4,t1" {
		t.Fatalf("after sort = %s, want t3,t2,t4,t1", got)
	}
	if a.undoRemove == nil || a.undoRemove.kind != undoKindOrder {
		t.Fatalf("undo snapshot = %#v, want order snapshot", a.undoRemove)
	}
	runPlaylistKey(t, a, "u")
	if got := playlistIDs(a.plTracks); got != "t1,t2,t3,t4" {
		t.Fatalf("after undo = %s, want t1,t2,t3,t4", got)
	}
	if a.statusMsg != T("playlist_order_restored") {
		t.Fatalf("status = %q, want %q", a.statusMsg, T("playlist_order_restored"))
	}
	if got, ok := a.playlistCursorTrack(); !ok || got.ID != "t3" {
		t.Fatalf("cursor track after undo = %q ok=%v, want t3", got.ID, ok)
	}
	if a.undoRemove != nil {
		t.Fatal("undo snapshot not cleared after restore")
	}
	stored, err := a.st.GetPlaylistTracks(pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := playlistIDs(stored); got != "t1,t2,t3,t4" {
		t.Fatalf("stored order after undo = %s, want t1,t2,t3,t4", got)
	}
}

func TestPlaylistShuffleUndoRestoresOrder(t *testing.T) {
	a := reorderUndoApp(t)
	// Deterministic Fisher-Yates: always swap with index 0.
	playlistShuffleRand = func(int) int { return 0 }
	runPlaylistKey(t, a, "S")
	shuffled := playlistIDs(a.plTracks)
	if shuffled == "t1,t2,t3,t4" {
		t.Fatal("shuffle did not change order")
	}
	if !strings.Contains(a.statusMsg, "Shuffled 4") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	runPlaylistKey(t, a, "u")
	if got := playlistIDs(a.plTracks); got != "t1,t2,t3,t4" {
		t.Fatalf("after undo = %s, want t1,t2,t3,t4", got)
	}
	if a.statusMsg != T("playlist_order_restored") {
		t.Fatalf("status = %q, want order restored", a.statusMsg)
	}
	stored, _ := a.st.GetPlaylistTracks(a.currentPlaylist().ID)
	if got := playlistIDs(stored); got != "t1,t2,t3,t4" {
		t.Fatalf("stored after undo = %s, want t1,t2,t3,t4", got)
	}
}

func TestPlaylistReorderUndoOnlyLatestOperation(t *testing.T) {
	a := reorderUndoApp(t)
	runPlaylistKey(t, a, "o") // title: t3,t2,t4,t1
	if got := playlistIDs(a.plTracks); got != "t3,t2,t4,t1" {
		t.Fatalf("after first sort = %s", got)
	}
	runPlaylistKey(t, a, "o") // album: t3,t1,t4,t2
	if got := playlistIDs(a.plTracks); got != "t3,t1,t4,t2" {
		t.Fatalf("after second sort = %s", got)
	}
	runPlaylistKey(t, a, "u")
	if got := playlistIDs(a.plTracks); got != "t3,t2,t4,t1" {
		t.Fatalf("undo after two sorts = %s, want t3,t2,t4,t1", got)
	}
}

func TestPlaylistReorderUndoExpiresWhenPlaylistChanged(t *testing.T) {
	a := reorderUndoApp(t)
	a.trackCursor = 0
	runPlaylistKey(t, a, "o") // sorted: t3,t2,t4,t1
	// Remove a track: the playlist no longer has the post-sort sequence and
	// the removal's own snapshot replaces the order snapshot.
	a.trackCursor = 0
	runPlaylistKey(t, a, "x")
	if a.undoRemove == nil || a.undoRemove.kind != undoKindRemove {
		t.Fatalf("snapshot after remove = %#v", a.undoRemove)
	}
	// A stale order snapshot must also expire when the playlist changed.
	a.undoRemove = &undoRemove{
		kind:       undoKindOrder,
		playlistID: a.currentPlaylist().ID,
		order:      []string{"t1", "t2", "t3", "t4"},
		target:     []string{"t3", "t2", "t4", "t1"},
		expiresAt:  time.Now().Add(time.Minute),
	}
	before := playlistIDs(a.plTracks)
	cmd := a.handlePlaylistTracksKey(runeMsg("u"))
	if cmd != nil {
		t.Fatal("stale order snapshot issued a command")
	}
	if got := playlistIDs(a.plTracks); got != before {
		t.Fatalf("undo after change = %s, want unchanged %s", got, before)
	}
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("status = %q, want undo_expired", a.statusMsg)
	}
	if a.undoRemove != nil {
		t.Fatal("expired snapshot not cleared")
	}
}

func TestPlaylistReorderUndoExpiredAndCrossPlaylist(t *testing.T) {
	a := reorderUndoApp(t)
	runPlaylistKey(t, a, "o")
	a.undoRemove.expiresAt = time.Now().Add(-time.Second)
	before := playlistIDs(a.plTracks)
	cmd := a.handlePlaylistTracksKey(runeMsg("u"))
	if cmd != nil {
		t.Fatal("expired undo issued a command")
	}
	if a.statusMsg != T("undo_expired") || playlistIDs(a.plTracks) != before {
		t.Fatalf("expired undo changed state: status=%q order=%s", a.statusMsg, playlistIDs(a.plTracks))
	}

	// Cross-playlist: snapshot belongs to another playlist.
	a.trackCursor = 0
	runPlaylistKey(t, a, "o")
	a.undoRemove.playlistID = "other-playlist"
	before = playlistIDs(a.plTracks)
	cmd = a.handlePlaylistTracksKey(runeMsg("u"))
	if cmd != nil {
		t.Fatal("cross-playlist undo issued a command")
	}
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("cross-playlist status = %q", a.statusMsg)
	}
	if playlistIDs(a.plTracks) != before {
		t.Fatalf("cross-playlist undo changed order: %s", playlistIDs(a.plTracks))
	}
}

func TestPlaylistSortUndoFilteredCursorBackToRealTrack(t *testing.T) {
	a := reorderUndoApp(t)
	a.searchInput.SetValue("apple")
	a.applyPlaylistFilter()
	if a.plFiltered == nil || a.playlistViewLen() != 1 {
		t.Fatalf("setup filter view = %d", a.playlistViewLen())
	}
	runPlaylistKey(t, a, "o")
	if a.plFiltered != nil {
		t.Fatal("sort did not clear filter")
	}
	runPlaylistKey(t, a, "u")
	if got := playlistIDs(a.plTracks); got != "t1,t2,t3,t4" {
		t.Fatalf("after undo = %s", got)
	}
	if got, ok := a.playlistCursorTrack(); !ok || got.ID != "t2" {
		t.Fatalf("cursor track = %q ok=%v, want t2", got.ID, ok)
	}
}

func TestPlaylistRemoveSnapshotOverridesReorderSnapshot(t *testing.T) {
	a := reorderUndoApp(t)
	runPlaylistKey(t, a, "o")
	if a.undoRemove == nil || a.undoRemove.kind != undoKindOrder {
		t.Fatal("sort did not arm order snapshot")
	}
	a.trackCursor = 0
	cmd := a.handlePlaylistTracksKey(runeMsg("x"))
	if cmd == nil || a.undoRemove == nil || a.undoRemove.kind != undoKindRemove {
		t.Fatalf("remove snapshot = %#v", a.undoRemove)
	}
	if msg, ok := cmd().(playlistTracksLoadedMsg); ok {
		if _, err := a.Update(msg); err != nil {
			t.Fatal(err)
		}
	}
	// Undo restores the removed track, not the pre-sort order.
	runPlaylistKey(t, a, "u")
	if len(a.plTracks) != 4 {
		t.Fatalf("tracks after undo remove = %d, want 4", len(a.plTracks))
	}
	found := false
	for _, tr := range a.plTracks {
		if tr.ID == "t3" {
			found = true
		}
	}
	if !found {
		t.Fatalf("removed track t3 not restored: %s", playlistIDs(a.plTracks))
	}
}

func TestPlaylistReorderUndoSnapshotKeepsTargetValidation(t *testing.T) {
	a := reorderUndoApp(t)
	runPlaylistKey(t, a, "o")
	snap := a.undoRemove
	if !a.playlistOrderMatches(snap) {
		t.Fatal("fresh snapshot should match playlist")
	}
	a.plTracks = append(a.plTracks[:0:0], a.plTracks...)
	a.plTracks[0], a.plTracks[1] = a.plTracks[1], a.plTracks[0]
	if a.playlistOrderMatches(snap) {
		t.Fatal("swapped order must not match snapshot target")
	}
}
