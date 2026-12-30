package tui

import (
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

func moveUndoApp(t *testing.T) *App {
	t.Helper()
	a, _ := sortPlaylistTestApp(t)
	a.plTracks = []library.Track{
		{ID: "t1", Title: "One"},
		{ID: "t2", Title: "Two"},
		{ID: "t3", Title: "Three"},
		{ID: "t4", Title: "Four"},
	}
	return a
}

func TestPlaylistMoveUndoRestoresOrderAndCursor(t *testing.T) {
	a := moveUndoApp(t)
	a.trackCursor = 1 // t2
	runPlaylistKey(t, a, "J")
	if got := playlistIDs(a.plTracks); got != "t1,t3,t2,t4" {
		t.Fatalf("after J = %s", got)
	}
	if a.undoRemove == nil || a.undoRemove.kind != undoKindOrder {
		t.Fatalf("snapshot = %#v, want order snapshot", a.undoRemove)
	}
	runPlaylistKey(t, a, "u")
	if got := playlistIDs(a.plTracks); got != "t1,t2,t3,t4" {
		t.Fatalf("after undo = %s", got)
	}
	if a.statusMsg != T("playlist_order_restored") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	if got, ok := a.playlistCursorTrack(); !ok || got.ID != "t2" {
		t.Fatalf("cursor = %q ok=%v, want t2", got.ID, ok)
	}
	stored, _ := a.st.GetPlaylistTracks(a.currentPlaylist().ID)
	if got := playlistIDs(stored); got != "t1,t2,t3,t4" {
		t.Fatalf("stored = %s, want t1,t2,t3,t4", got)
	}
	if a.undoRemove != nil {
		t.Fatal("snapshot not cleared")
	}
}

func TestPlaylistMoveUpUndo(t *testing.T) {
	a := moveUndoApp(t)
	a.trackCursor = 3 // t4
	runPlaylistKey(t, a, "K")
	if got := playlistIDs(a.plTracks); got != "t1,t2,t4,t3" {
		t.Fatalf("after K = %s", got)
	}
	runPlaylistKey(t, a, "u")
	if got := playlistIDs(a.plTracks); got != "t1,t2,t3,t4" {
		t.Fatalf("after undo = %s", got)
	}
	if got, ok := a.playlistCursorTrack(); !ok || got.ID != "t4" {
		t.Fatalf("cursor = %q ok=%v, want t4", got.ID, ok)
	}
}

func TestPlaylistMoveUndoOnlyLatestMove(t *testing.T) {
	a := moveUndoApp(t)
	a.trackCursor = 1
	runPlaylistKey(t, a, "J") // t1,t3,t2,t4, cursor 2
	runPlaylistKey(t, a, "J") // t1,t3,t4,t2, cursor 3
	if got := playlistIDs(a.plTracks); got != "t1,t3,t4,t2" {
		t.Fatalf("after two moves = %s", got)
	}
	runPlaylistKey(t, a, "u")
	if got := playlistIDs(a.plTracks); got != "t1,t3,t2,t4" {
		t.Fatalf("undo after two moves = %s", got)
	}
}

func TestPlaylistMoveBoundaryKeepsPreviousSnapshot(t *testing.T) {
	a := moveUndoApp(t)
	a.trackCursor = 1
	runPlaylistKey(t, a, "J") // snapshot: order t1..t4, target t1,t3,t2,t4
	a.trackCursor = 0
	runPlaylistKey(t, a, "K") // boundary: no change, snapshot kept
	if a.undoRemove == nil || strings.Join(a.undoRemove.order, ",") != "t1,t2,t3,t4" {
		t.Fatalf("boundary move overwrote snapshot: %#v", a.undoRemove)
	}
	runPlaylistKey(t, a, "u")
	if got := playlistIDs(a.plTracks); got != "t1,t2,t3,t4" {
		t.Fatalf("after undo = %s", got)
	}
}

func TestPlaylistMoveUndoExpiresAfterRemove(t *testing.T) {
	a := moveUndoApp(t)
	a.trackCursor = 1
	runPlaylistKey(t, a, "J") // t1,t3,t2,t4
	// Remove a track: it replaces the order snapshot with a remove snapshot.
	a.trackCursor = 0
	runPlaylistKey(t, a, "x")
	if a.undoRemove == nil || a.undoRemove.kind != undoKindRemove {
		t.Fatalf("snapshot after remove = %#v", a.undoRemove)
	}
	// Undo restores the removed track rather than the pre-move order.
	runPlaylistKey(t, a, "u")
	if len(a.plTracks) != 4 {
		t.Fatalf("after undo remove = %s", playlistIDs(a.plTracks))
	}
	found := false
	for _, tr := range a.plTracks {
		if tr.ID == "t3" {
			found = true
		}
	}
	if !found {
		t.Fatal("removed track not restored")
	}
}

func TestPlaylistMoveUndoExpiredByAnotherSourcePlaylist(t *testing.T) {
	a := moveUndoApp(t)
	a.trackCursor = 1
	runPlaylistKey(t, a, "J")
	a.undoRemove.playlistID = "other"
	before := playlistIDs(a.plTracks)
	cmd := a.handlePlaylistTracksKey(runeMsg("u"))
	if cmd != nil {
		t.Fatal("cross-playlist move undo issued a command")
	}
	if a.statusMsg != T("undo_expired") || playlistIDs(a.plTracks) != before {
		t.Fatalf("status=%q order=%s", a.statusMsg, playlistIDs(a.plTracks))
	}
}

func TestPlaylistMoveUndoUnderFilter(t *testing.T) {
	a := moveUndoApp(t)
	// Fixture titles searched are Zebra, apple, Album, middle: "e" matches
	// Zebra and middle (two of four rows).
	a.searchInput.SetValue("e")
	a.applyPlaylistFilter()
	if a.plFiltered == nil || a.playlistViewLen() != 2 {
		t.Fatalf("setup filter view = %d (%v)", a.playlistViewLen(), a.plFiltered)
	}
	firstID, _, ok := a.playlistCursorTrackInfo()
	if !ok {
		t.Fatal("no cursor track")
	}
	// Moving the first filtered row down one real position.
	runPlaylistKey(t, a, "J")
	afterMove := playlistIDs(a.plTracks)
	if afterMove == "t1,t2,t3,t4" {
		t.Fatalf("filtered move did not reorder")
	}
	runPlaylistKey(t, a, "u")
	if got := playlistIDs(a.plTracks); got != "t1,t2,t3,t4" {
		t.Fatalf("after undo = %s", got)
	}
	if got, ok := a.playlistCursorTrack(); !ok || got.ID != firstID.ID {
		t.Fatalf("cursor = %q ok=%v, want %q", got.ID, ok, firstID.ID)
	}
}
