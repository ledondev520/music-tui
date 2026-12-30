package tui

import (
	"strings"
	"testing"
	"time"
)

func queueShuffleApp() *App {
	a := queueUndoApp()
	return a
}

func TestQueueShuffleKeepsSetAndUndoRestoresOrder(t *testing.T) {
	a := queueShuffleApp()
	// Extend the fixture queue to 5 entries.
	a.ids = []string{"t1", "t2", "t3", "t4", "t5"}
	a.cursor = 2
	// Deterministic reversed-ish sequence: for i=4..1 pick j=0.
	oldRand := queueShuffleRand
	queueShuffleRand = func(n int) int { return 0 }
	t.Cleanup(func() { queueShuffleRand = oldRand })

	a.handleQueueKey(runeMsg("S"))
	if len(a.ids) != 5 {
		t.Fatalf("queue length changed: %v", a.ids)
	}
	// Swapping i with 0 for i=4..1 rotates the head to the end.
	if strings.Join(a.ids, ",") != "t2,t3,t4,t5,t1" {
		t.Fatalf("shuffled = %v, want t2,t3,t4,t5,t1", a.ids)
	}
	if a.cursor != 0 {
		t.Fatalf("cursor after shuffle = %d, want 0", a.cursor)
	}
	if !strings.Contains(a.statusMsg, "5") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	// Undo restores the original order and cursor.
	a.handleQueueKey(runeMsg("u"))
	if strings.Join(a.ids, ",") != "t1,t2,t3,t4,t5" {
		t.Fatalf("restored = %v, want t1,t2,t3,t4,t5", a.ids)
	}
	if a.cursor != 2 {
		t.Fatalf("cursor after undo = %d, want 2", a.cursor)
	}
}

func TestQueueShuffleNoopAndExpired(t *testing.T) {
	a := queueShuffleApp()
	a.ids = []string{"t1"}
	a.statusMsg = ""
	a.handleQueueKey(runeMsg("S"))
	if len(a.ids) != 1 || a.statusMsg != "" {
		t.Fatalf("single-entry shuffle changed state: %v %q", a.ids, a.statusMsg)
	}
	a.ids = nil
	a.handleQueueKey(runeMsg("S"))
	if len(a.ids) != 0 {
		t.Fatalf("empty shuffle changed queue: %v", a.ids)
	}

	b := queueShuffleApp()
	b.ids = []string{"t1", "t2", "t3"}
	oldRand := queueShuffleRand
	queueShuffleRand = func(n int) int { return 0 }
	t.Cleanup(func() { queueShuffleRand = oldRand })
	b.handleQueueKey(runeMsg("S"))
	b.undoClear.expiresAt = time.Now().Add(-time.Second)
	b.handleQueueKey(runeMsg("u"))
	if b.statusMsg != T("undo_expired") {
		t.Fatalf("expired status = %q", b.statusMsg)
	}
	if b.ids[0] != "t2" {
		t.Fatalf("expired undo restored order: %v", b.ids)
	}

	c := queueShuffleApp()
	c.ids = []string{"t1", "t2", "t3"}
	c.handleQueueKey(runeMsg("S"))
	c.enqueue("t4", false) // queue changed after shuffle
	c.handleQueueKey(runeMsg("u"))
	if c.statusMsg != T("undo_expired") {
		t.Fatalf("changed-queue status = %q", c.statusMsg)
	}
}

func TestQueueShuffleClearsFilter(t *testing.T) {
	a := queueShuffleApp()
	a.ids = []string{"t1", "t2", "t3", "t4"}
	a.qQuery = "t1"
	a.qFiltered = []int{0}
	a.searchInput.SetValue("t1")
	oldRand := queueShuffleRand
	queueShuffleRand = func(n int) int { return 0 }
	t.Cleanup(func() { queueShuffleRand = oldRand })
	a.handleQueueKey(runeMsg("S"))
	if a.qQuery != "" || a.qFiltered != nil {
		t.Fatalf("filter not cleared: %q %v", a.qQuery, a.qFiltered)
	}
	if a.queueViewLen() != 4 {
		t.Fatalf("view len = %d, want 4", a.queueViewLen())
	}
}

func TestQueueShuffleKeymapAndREADME(t *testing.T) {
	a := testApp()
	if got, ok := registry.Resolve([]Scope{scopeOverlayQueue, scopeGlobal}, runeMsg("S"), a); !ok || got != actionQueueShuffle {
		t.Fatalf("queue S = %q, want queue.shuffle", got)
	}
	if got, ok := registry.Resolve([]Scope{scopePlaylistTracks, scopeTracklist, scopeGlobal}, runeMsg("S"), a); !ok || got != actionPlaylistShuffle {
		t.Fatalf("playlist tracks S = %q, want playlist.shuffle", got)
	}
}
