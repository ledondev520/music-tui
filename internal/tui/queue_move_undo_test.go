package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
)

func queueMoveUndoApp() *App {
	a := testApp(
		library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One", Artist: "A", FileFormat: "MP3"},
		library.Track{ID: "t2", Path: "/m/2.mp3", Title: "Two", Artist: "B", FileFormat: "MP3"},
		library.Track{ID: "t3", Path: "/m/3.mp3", Title: "Three", Artist: "C", FileFormat: "MP3"},
		library.Track{ID: "t4", Path: "/m/4.mp3", Title: "Four", Artist: "D", FileFormat: "MP3"},
	)
	a.W, a.H = 100, 30
	a.activeTab = tabLocal
	a.ids = []string{"t1", "t2", "t3", "t4"}
	a.cursor = 1
	a.activeOvl = overlayQueue
	a.ovlScrollRow = 0
	return a
}

func TestQueueMoveUndoRestoresOrderAndCursor(t *testing.T) {
	a := queueMoveUndoApp()
	a.handleQueueKey(runeMsg("J"))
	if strings.Join(a.ids, ",") != "t1,t3,t2,t4" {
		t.Fatalf("after J = %v", a.ids)
	}
	if a.cursor != 2 {
		t.Fatalf("cursor after J = %d, want 2", a.cursor)
	}
	if a.undoClear == nil || a.undoClear.kind != undoQueueMoveOp {
		t.Fatalf("undo snapshot = %#v, want move snapshot", a.undoClear)
	}
	a.handleQueueKey(runeMsg("u"))
	if strings.Join(a.ids, ",") != "t1,t2,t3,t4" {
		t.Fatalf("after undo = %v, want t1,t2,t3,t4", a.ids)
	}
	if a.cursor != 1 {
		t.Fatalf("cursor after undo = %d, want 1 (moved entry)", a.cursor)
	}
	if !strings.Contains(a.statusMsg, "4") {
		t.Fatalf("status = %q, want restored notice", a.statusMsg)
	}
	if a.undoClear != nil {
		t.Fatal("undo snapshot not consumed")
	}
}

func TestQueueMoveUpUndo(t *testing.T) {
	a := queueMoveUndoApp()
	a.cursor = 3 // t4
	a.handleQueueKey(runeMsg("K"))
	if strings.Join(a.ids, ",") != "t1,t2,t4,t3" {
		t.Fatalf("after K = %v", a.ids)
	}
	a.handleQueueKey(runeMsg("u"))
	if strings.Join(a.ids, ",") != "t1,t2,t3,t4" {
		t.Fatalf("after undo = %v", a.ids)
	}
	if a.cursor != 3 {
		t.Fatalf("cursor after undo = %d, want 3", a.cursor)
	}
}

func TestQueueMoveUndoOnlyLatestMove(t *testing.T) {
	a := queueMoveUndoApp()
	a.handleQueueKey(runeMsg("J")) // t1,t3,t2,t4 cursor 2
	a.handleQueueKey(runeMsg("J")) // t1,t3,t4,t2 cursor 3
	if strings.Join(a.ids, ",") != "t1,t3,t4,t2" {
		t.Fatalf("after two moves = %v", a.ids)
	}
	a.handleQueueKey(runeMsg("u"))
	if strings.Join(a.ids, ",") != "t1,t3,t2,t4" {
		t.Fatalf("undo after two moves = %v, want one move back", a.ids)
	}
	if a.cursor != 2 {
		t.Fatalf("cursor = %d, want 2", a.cursor)
	}
}

func TestQueueMoveUndoExpiresWhenQueueChanged(t *testing.T) {
	a := queueMoveUndoApp()
	a.handleQueueKey(runeMsg("J"))
	a.enqueue("t5", false)
	before := append([]string(nil), a.ids...)
	a.handleQueueKey(runeMsg("u"))
	if strings.Join(a.ids, ",") != strings.Join(before, ",") {
		t.Fatalf("undo after enqueue changed queue: %v", a.ids)
	}
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("status = %q, want undo_expired", a.statusMsg)
	}
}

func TestQueueMoveUndoExpiredAndNoRecord(t *testing.T) {
	a := queueMoveUndoApp()
	if cmd := a.handleQueueKey(runeMsg("u")); cmd != nil {
		t.Fatal("u without record issued a command")
	}
	if a.statusMsg != T("queue_undo_none") {
		t.Fatalf("no-record status = %q", a.statusMsg)
	}
	a.handleQueueKey(runeMsg("J"))
	a.undoClear.expiresAt = time.Now().Add(-time.Second)
	before := append([]string(nil), a.ids...)
	a.handleQueueKey(runeMsg("u"))
	if strings.Join(a.ids, ",") != strings.Join(before, ",") || a.statusMsg != T("undo_expired") {
		t.Fatalf("expired undo changed state: %v %q", a.ids, a.statusMsg)
	}
}

func TestQueueMoveBoundaryKeepsPreviousSnapshot(t *testing.T) {
	a := queueMoveUndoApp()
	a.handleQueueKey(runeMsg("J")) // snapshot for t2 move: t1,t2,t3,t4 cursor 1
	a.cursor = 0
	a.handleQueueKey(runeMsg("K")) // out of bounds: no change, snapshot kept
	if a.undoClear == nil || a.undoClear.kind != undoQueueMoveOp {
		t.Fatal("boundary move dropped the previous snapshot")
	}
	if a.undoClear.cursor != 1 {
		t.Fatalf("snapshot cursor = %d, want 1", a.undoClear.cursor)
	}
	a.handleQueueKey(runeMsg("u"))
	if strings.Join(a.ids, ",") != "t1,t2,t3,t4" {
		t.Fatalf("undo after boundary = %v", a.ids)
	}
}

func TestQueueMoveUndoUnderFilter(t *testing.T) {
	a := queueMoveUndoApp()
	// Filter on "o": matches One, Two and Four (not Three).
	a.searchInput.SetValue("o")
	a.applyQueueFilter()
	if a.qFiltered == nil || a.queueViewLen() != 3 {
		t.Fatalf("setup filter view = %d, want 3", a.queueViewLen())
	}
	// Select the first filtered row and move it down.
	firstID := a.queueIDAt(0)
	a.cursor = 0
	a.handleQueueKey(runeMsg("J"))
	afterMove := strings.Join(a.ids, ",")
	if afterMove == "t1,t2,t3,t4" {
		t.Fatal("filtered move did not change order")
	}
	if !a.queueMatches(firstID, a.qQuery) {
		t.Fatalf("first filtered entry %q no longer matches", firstID)
	}
	a.handleQueueKey(runeMsg("u"))
	if strings.Join(a.ids, ",") != "t1,t2,t3,t4" {
		t.Fatalf("after filtered undo = %v", a.ids)
	}
	if got := a.queueIDAt(a.cursor); got != firstID {
		t.Fatalf("cursor entry after undo = %q, want %q", got, firstID)
	}
}
