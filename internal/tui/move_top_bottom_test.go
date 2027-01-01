package tui

import (
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func TestQueueMoveTopBottomUndo(t *testing.T) {
	a := queueMoveUndoApp()
	a.cursor = 2 // t3
	a.handleQueueKey(runeMsg("T"))
	if got := strings.Join(a.ids, ","); got != "t3,t1,t2,t4" {
		t.Fatalf("after T = %s, want t3,t1,t2,t4", got)
	}
	if a.cursor != 0 {
		t.Fatalf("cursor after T = %d, want 0", a.cursor)
	}
	if a.undoClear == nil || a.undoClear.kind != undoQueueMoveOp {
		t.Fatalf("undo snapshot = %#v, want move snapshot", a.undoClear)
	}
	a.handleQueueKey(runeMsg("u"))
	if got := strings.Join(a.ids, ","); got != "t1,t2,t3,t4" {
		t.Fatalf("after undo = %s, want t1,t2,t3,t4", got)
	}
	if a.cursor != 2 {
		t.Fatalf("cursor after undo = %d, want 2", a.cursor)
	}

	// B moves the first entry to the end.
	a.cursor = 0 // t1
	a.handleQueueKey(runeMsg("B"))
	if got := strings.Join(a.ids, ","); got != "t2,t3,t4,t1" {
		t.Fatalf("after B = %s, want t2,t3,t4,t1", got)
	}
	if a.cursor != 3 {
		t.Fatalf("cursor after B = %d, want 3", a.cursor)
	}

	// Already at the edge: no-op and snapshot kept.
	prev := a.undoClear
	a.handleQueueKey(runeMsg("B"))
	if a.undoClear != prev {
		t.Fatal("edge no-op replaced undo snapshot")
	}
}

func TestPlaylistMoveTopBottomUndoAndPersist(t *testing.T) {
	a := reorderUndoApp(t)
	a.trackCursor = 2 // t3
	runPlaylistKey(t, a, "T")
	if got := playlistIDs(a.plTracks); got != "t3,t1,t2,t4" {
		t.Fatalf("after T = %s, want t3,t1,t2,t4", got)
	}
	if a.undoRemove == nil || a.undoRemove.kind != undoKindOrder {
		t.Fatalf("undo snapshot = %#v, want order snapshot", a.undoRemove)
	}
	stored, err := a.st.GetPlaylistTracks(a.currentPlaylist().ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := playlistIDs(stored); got != "t3,t1,t2,t4" {
		t.Fatalf("persisted after T = %s, want t3,t1,t2,t4", got)
	}
	if got, ok := a.playlistCursorTrack(); !ok || got.ID != "t3" {
		t.Fatalf("cursor after T = %+v ok=%v, want t3", got, ok)
	}
	runPlaylistKey(t, a, "u")
	if got := playlistIDs(a.plTracks); got != "t1,t2,t3,t4" {
		t.Fatalf("after undo = %s, want t1,t2,t3,t4", got)
	}

	// B moves the first track to the end.
	a.trackCursor = 0 // t1
	runPlaylistKey(t, a, "B")
	if got := playlistIDs(a.plTracks); got != "t2,t3,t4,t1" {
		t.Fatalf("after B = %s, want t2,t3,t4,t1", got)
	}
	stored, err = a.st.GetPlaylistTracks(a.currentPlaylist().ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := playlistIDs(stored); got != "t2,t3,t4,t1" {
		t.Fatalf("persisted after B = %s, want t2,t3,t4,t1", got)
	}

	// Edge no-op keeps the snapshot.
	prev := a.undoRemove
	a.trackCursor = 3 // t1 already last
	runPlaylistKey(t, a, "B")
	if a.undoRemove != prev {
		t.Fatal("edge no-op replaced undo snapshot")
	}
}

func TestPlaylistListMoveTopBottomUndo(t *testing.T) {
	a, st := reorderTestApp(t)
	// Favorites, Alpha, Bravo, Charlie.
	a.listCursor = 3 // Charlie
	if cmd := a.handlePlaylistListKey(runeMsg("T")); cmd == nil {
		t.Fatal("T returned no command")
	} else {
		if msg, ok := cmd().(playlistsLoadedMsg); ok {
			if _, err := a.Update(msg); err != nil {
				t.Fatal(err)
			}
		}
	}
	if a.undoDelete == nil || a.undoDelete.kind != undoPlaylistKindMove {
		t.Fatalf("undo snapshot = %#v, want move snapshot", a.undoDelete)
	}
	if got := strings.Join(listNames(a), ","); got != "Favorites,Charlie,Alpha,Bravo" {
		t.Fatalf("after T = %s", got)
	}
	if a.currentPlaylist().Name != "Charlie" {
		t.Fatalf("cursor after T = %q, want Charlie", a.currentPlaylist().Name)
	}
	// Persisted order.
	pls, err := st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	if pls[1].Name != "Charlie" || pls[2].Name != "Alpha" || pls[3].Name != "Bravo" {
		t.Fatalf("store order = %s,%s,%s", pls[1].Name, pls[2].Name, pls[3].Name)
	}
	// Undo restores original order.
	if cmd := a.handlePlaylistListKey(runeMsg("u")); cmd == nil {
		t.Fatal("u returned no command")
	} else {
		msg, ok := cmd().(playlistsLoadedMsg)
		if !ok || msg.err != nil {
			t.Fatalf("undo msg = %#v", msg)
		}
		if _, err := a.Update(msg); err != nil {
			t.Fatal(err)
		}
	}
	if got := strings.Join(listNames(a), ","); got != "Favorites,Alpha,Bravo,Charlie" {
		t.Fatalf("after undo = %s", got)
	}
	// Move Alpha (index 1) to bottom.
	a.listCursor = 1
	if cmd := a.handlePlaylistListKey(runeMsg("B")); cmd == nil {
		t.Fatal("B returned no command")
	} else if msg, ok := cmd().(playlistsLoadedMsg); ok {
		if _, err := a.Update(msg); err != nil {
			t.Fatal(err)
		}
	}
	if got := strings.Join(listNames(a), ","); got != "Favorites,Bravo,Charlie,Alpha" {
		t.Fatalf("after B = %s", got)
	}
	// Edge no-op keeps snapshot.
	prev := a.undoDelete
	a.listCursor = 3 // Alpha already last
	if cmd := a.handlePlaylistListKey(runeMsg("B")); cmd != nil {
		t.Fatalf("edge B returned command")
	}
	if a.undoDelete != prev {
		t.Fatal("edge no-op replaced undo snapshot")
	}
	// Favorites cannot move.
	a.listCursor = 0
	if cmd := a.handlePlaylistListKey(runeMsg("T")); cmd != nil {
		t.Fatalf("favorites T returned command")
	}
	var _ = store.FavoritesPlaylistID
}
