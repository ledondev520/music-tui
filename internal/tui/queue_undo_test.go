package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
)

func queueUndoApp() *App {
	a := testApp(
		library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One", Artist: "A", FileFormat: "MP3"},
		library.Track{ID: "t2", Path: "/m/2.mp3", Title: "Two", Artist: "B", FileFormat: "MP3"},
		library.Track{ID: "t3", Path: "/m/3.mp3", Title: "Three", Artist: "C", FileFormat: "MP3"},
	)
	a.W, a.H = 100, 30
	a.activeTab = tabLocal
	a.ids = []string{"t1", "t2", "t3"}
	a.cursor = 1
	a.activeOvl = overlayQueue
	a.ovlScrollRow = 0
	return a
}

func TestQueueClearUndoRestoresOrderAndCursor(t *testing.T) {
	a := queueUndoApp()
	a.handleQueueKey(runeMsg("C"))
	if len(a.ids) != 0 {
		t.Fatalf("queue after clear = %v, want empty", a.ids)
	}
	if a.statusMsg != T("queue_cleared") {
		t.Errorf("status after clear = %q, want cleared notice", a.statusMsg)
	}
	a.handleQueueKey(runeMsg("u"))
	if strings.Join(a.ids, ",") != "t1,t2,t3" {
		t.Fatalf("queue after undo = %v, want [t1 t2 t3]", a.ids)
	}
	if a.cursor != 1 {
		t.Fatalf("cursor after undo = %d, want 1", a.cursor)
	}
	if a.statusMsg != "Restored 3 queued tracks" && !strings.Contains(a.statusMsg, "3") {
		t.Errorf("status after undo = %q, want restored notice", a.statusMsg)
	}
	if a.undoClear != nil {
		t.Fatal("undo snapshot not consumed after restoring")
	}
	// A second undo has nothing to restore.
	a.handleQueueKey(runeMsg("C"))
	a.handleQueueKey(runeMsg("u"))
	a.handleQueueKey(runeMsg("u"))
	if a.statusMsg != T("queue_undo_none") {
		t.Errorf("status after second undo = %q, want nothing-to-undo notice", a.statusMsg)
	}
	if strings.Join(a.ids, ",") != "t1,t2,t3" {
		t.Fatalf("queue after second undo = %v", a.ids)
	}
}

func TestQueueClearUndoExpires(t *testing.T) {
	a := queueUndoApp()
	a.handleQueueKey(runeMsg("C"))
	a.undoClear.expiresAt = time.Now().Add(-time.Second)
	a.handleQueueKey(runeMsg("u"))
	if len(a.ids) != 0 {
		t.Fatalf("expired undo restored queue: %v", a.ids)
	}
	if a.statusMsg != T("undo_expired") {
		t.Errorf("status = %q, want undo expired", a.statusMsg)
	}
	if a.undoClear != nil {
		t.Fatal("expired snapshot was not cleared")
	}
}

func TestQueueClearUndoRefusedWhenQueueRefilled(t *testing.T) {
	a := queueUndoApp()
	a.handleQueueKey(runeMsg("C"))
	a.enqueue("t2", false)
	a.handleQueueKey(runeMsg("u"))
	if strings.Join(a.ids, ",") != "t2" {
		t.Fatalf("queue after refused undo = %v, want [t2]", a.ids)
	}
	if a.statusMsg != T("undo_expired") {
		t.Errorf("status = %q, want undo expired", a.statusMsg)
	}
}

func TestQueueClearUndoNoRecord(t *testing.T) {
	a := queueUndoApp()
	a.handleQueueKey(runeMsg("u"))
	if strings.Join(a.ids, ",") != "t1,t2,t3" {
		t.Fatalf("queue changed by undo without record: %v", a.ids)
	}
	if a.statusMsg != T("queue_undo_none") {
		t.Errorf("status = %q, want nothing-to-undo", a.statusMsg)
	}
}

func TestQueueClearUndoRestoresFullQueueFromFilteredClear(t *testing.T) {
	a := queueUndoApp()
	// Apply a filter that shows only one row, move the cursor to it, clear,
	// then undo: the full queue (not the filtered subset) must come back and
	// the filter must stay cleared (clearing resets it).
	a.searchInput.SetValue("three")
	a.applyQueueFilter()
	if a.queueViewLen() != 1 {
		t.Fatalf("filtered view = %d, want 1", a.queueViewLen())
	}
	a.handleQueueKey(runeMsg("C"))
	if len(a.ids) != 0 || a.qQuery != "" || a.qFiltered != nil {
		t.Fatalf("after filtered clear ids=%v query=%q filtered=%v", a.ids, a.qQuery, a.qFiltered)
	}
	a.handleQueueKey(runeMsg("u"))
	if strings.Join(a.ids, ",") != "t1,t2,t3" {
		t.Fatalf("restored queue = %v, want full [t1 t2 t3]", a.ids)
	}
	if a.qQuery != "" || a.qFiltered != nil {
		t.Fatal("clear-undo resurrected the old queue filter")
	}
}

func TestQueueClearUndoSurvivesOverlayClose(t *testing.T) {
	a := queueUndoApp()
	a.handleQueueKey(runeMsg("C"))
	a.handleQueueKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayNone {
		t.Fatalf("overlay = %v after Esc, want none", a.activeOvl)
	}
	// Record survives close; reopen and undo within the window.
	a.handleKey(runeMsg("4"))
	if a.activeOvl != overlayQueue {
		t.Fatalf("overlay = %v after 4, want queue", a.activeOvl)
	}
	a.handleQueueKey(runeMsg("u"))
	if strings.Join(a.ids, ",") != "t1,t2,t3" {
		t.Fatalf("queue after reopen+undo = %v", a.ids)
	}
}

func TestQueueClearUndoInvalidatedByPlaySelected(t *testing.T) {
	a := queueUndoApp()
	a.handleQueueKey(runeMsg("C"))
	// Refill and play-selected: the old clear snapshot must not be usable.
	a.ids = []string{"t2", "t3"}
	a.cursor = 0
	cmd := a.handleQueueKey(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("play selected returned nil command")
	}
	if a.undoClear != nil {
		t.Fatal("play_selected did not invalidate clear-undo snapshot")
	}
	if strings.Join(a.ids, ",") != "t3" {
		t.Fatalf("queue after play selected = %v", a.ids)
	}
}

func TestQueueClearUndoInvalidatedByPopConsume(t *testing.T) {
	a := queueUndoApp()
	a.handleQueueKey(runeMsg("C"))
	a.ids = []string{"t1"}
	if id := a.popPlayableQueueID(); id != "t1" {
		t.Fatalf("popped %q, want t1", id)
	}
	if a.undoClear != nil {
		t.Fatal("pop did not invalidate clear-undo snapshot")
	}
	a.handleQueueKey(runeMsg("u"))
	if len(a.ids) != 0 || a.statusMsg != T("queue_undo_none") {
		t.Fatalf("undo after pop: ids=%v status=%q", a.ids, a.statusMsg)
	}
}

func TestQueueClearEmptyDoesNotOverwriteUndo(t *testing.T) {
	a := queueUndoApp()
	a.handleQueueKey(runeMsg("C"))
	// Clearing an already empty queue must not replace the snapshot.
	a.handleQueueKey(runeMsg("C"))
	a.handleQueueKey(runeMsg("u"))
	if strings.Join(a.ids, ",") != "t1,t2,t3" {
		t.Fatalf("queue after undo = %v, want original", a.ids)
	}
}

func TestQueueUndoClearKeymapAndHelp(t *testing.T) {
	a := queueUndoApp()
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("u"), a); !ok || got != actionQueueUndoClear {
		t.Fatalf("u in queue overlay resolved to %q, want %s", got, actionQueueUndoClear)
	}
	// The queue scope exposes the binding to the README table generator.
	found := false
	for _, bd := range registry.sortedBindings(scopeOverlayQueue, a) {
		if bd.Action == actionQueueUndoClear {
			found = true
		}
	}
	if !found {
		t.Fatal("queue overlay bindings missing queue.undo_clear")
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Undo queue enqueue, clear") {
		t.Fatal("README key table missing undo queue binding")
	}
	// Playlist track level keeps playlist.undo on u.
	a.activeOvl = overlayNone
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("u"), a); !ok || got != actionPlaylistUndo {
		t.Fatalf("u in playlist tracks resolved to %q, want %s", got, actionPlaylistUndo)
	}
}
