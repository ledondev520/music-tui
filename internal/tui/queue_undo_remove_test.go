package tui

import (
	"strings"
	"testing"
	"time"
)

func TestQueueRemoveUndoRestoresEntryAndCursor(t *testing.T) {
	a := queueUndoApp()
	// Cursor on t2 (index 1); remove it, then undo.
	a.handleQueueKey(runeMsg("x"))
	if strings.Join(a.ids, ",") != "t1,t3" {
		t.Fatalf("queue after remove = %v, want [t1 t3]", a.ids)
	}
	a.handleQueueKey(runeMsg("u"))
	if strings.Join(a.ids, ",") != "t1,t2,t3" {
		t.Fatalf("queue after undo remove = %v, want [t1 t2 t3]", a.ids)
	}
	if a.cursor != 1 {
		t.Fatalf("cursor after undo remove = %d, want 1", a.cursor)
	}
	if a.statusMsg != "Restored 3 queued tracks" {
		t.Fatalf("status after undo = %q", a.statusMsg)
	}
	if a.undoClear != nil {
		t.Fatal("undo snapshot not consumed")
	}
}

func TestQueueRemoveUndoExpiresAndRejectsChangedQueue(t *testing.T) {
	a := queueUndoApp()
	a.handleQueueKey(runeMsg("x"))
	a.undoClear.expiresAt = time.Now().Add(-time.Second)
	a.handleQueueKey(runeMsg("u"))
	if strings.Join(a.ids, ",") != "t1,t3" {
		t.Fatalf("expired undo changed queue: %v", a.ids)
	}
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("status = %q, want expired", a.statusMsg)
	}

	b := queueUndoApp()
	b.handleQueueKey(runeMsg("x"))
	// A subsequent enqueue changes the queue so the remove snapshot is void.
	b.enqueue("t4", false)
	b.handleQueueKey(runeMsg("u"))
	if strings.Join(b.ids, ",") != "t1,t3,t4" {
		t.Fatalf("undo after enqueue changed queue: %v", b.ids)
	}
	if b.statusMsg != T("undo_expired") {
		t.Fatalf("status = %q, want expired", b.statusMsg)
	}

	c := queueUndoApp()
	c.handleQueueKey(runeMsg("x"))
	c.handleQueueKey(runeMsg("J")) // move changes queue order
	c.handleQueueKey(runeMsg("J")) // second move restores the post-remove order
	c.handleQueueKey(runeMsg("u"))
	// After returning to the exact post-remove order, undo applies again.
	if strings.Join(c.ids, ",") != "t1,t2,t3" {
		t.Fatalf("queue after move-back and undo = %v, want [t1 t2 t3]", c.ids)
	}
}

func TestQueueUndoLatestSnapshotWins(t *testing.T) {
	a := queueUndoApp()
	// Remove t2, then clear the remaining queue: undo restores the cleared queue.
	a.handleQueueKey(runeMsg("x"))
	a.handleQueueKey(runeMsg("C"))
	a.handleQueueKey(runeMsg("u"))
	if strings.Join(a.ids, ",") != "t1,t3" {
		t.Fatalf("queue after undo = %v, want [t1 t3] (post-remove state)", a.ids)
	}

	b := queueUndoApp()
	// Clear first, then refill and remove: the remove snapshot takes over.
	b.handleQueueKey(runeMsg("C"))
	b.enqueue("t1", false)
	b.enqueue("t2", false)
	b.cursor = 0
	b.handleQueueKey(runeMsg("x"))
	b.handleQueueKey(runeMsg("u"))
	if strings.Join(b.ids, ",") != "t1,t2" {
		t.Fatalf("queue after undo = %v, want [t1 t2]", b.ids)
	}
}

func TestQueueRemoveUndoUnderFilter(t *testing.T) {
	a := queueUndoApp()
	a.searchInput.SetValue("t:three")
	a.applyQueueFilter()
	if a.queueViewLen() != 1 {
		t.Fatalf("filtered len = %d, want 1", a.queueViewLen())
	}
	a.cursor = 0
	a.handleQueueKey(runeMsg("x"))
	if strings.Join(a.ids, ",") != "t1,t2" {
		t.Fatalf("queue after filtered remove = %v, want [t1 t2]", a.ids)
	}
	a.handleQueueKey(runeMsg("u"))
	if strings.Join(a.ids, ",") != "t1,t2,t3" {
		t.Fatalf("queue after undo = %v, want [t1 t2 t3]", a.ids)
	}
	// The restored entry no longer matches the active filter, so the cursor
	// falls back to the first visible filtered row.
	if a.cursor != 0 {
		t.Fatalf("cursor after undo under filter = %d, want 0 (filter still active)", a.cursor)
	}
}
