package tui

import (
	"testing"
	"time"
)

func TestRecentSortUndoRestoresOrderAndCursor(t *testing.T) {
	a := recentSortTestApp()
	a.recentCursor = 1 // r2 apple
	a.handleRecentKey(runeMsg("o"))
	if got := recentSortIDs(a); got != "r3,r2,r1" {
		t.Fatalf("after sort = %s", got)
	}
	if a.recentSortUndo == nil {
		t.Fatal("sort did not arm undo")
	}
	a.handleRecentKey(runeMsg("u"))
	if got := recentSortIDs(a); got != "r1,r2,r3" {
		t.Fatalf("after undo = %s, want r1,r2,r3", got)
	}
	if a.recentSort != recentSortRecent {
		t.Fatalf("recentSort = %v, want default", a.recentSort)
	}
	if got, ok := a.recentTrackAtCursor(); !ok || got.ID != "r2" {
		t.Fatalf("cursor = %q ok=%v, want r2", got.ID, ok)
	}
	if a.statusMsg != T("sort_restored") {
		t.Fatalf("status = %q, want sort_restored", a.statusMsg)
	}
	if a.recentSortUndo != nil {
		t.Fatal("sort undo not cleared")
	}
	// History timestamps stay aligned with the restored order.
	if len(a.recentTimes) != 3 || a.recentTimes[0].Before(a.recentTimes[1]) {
		t.Fatalf("times = %v", a.recentTimes)
	}
}

func TestRecentSortUndoOnlyLatestSort(t *testing.T) {
	a := recentSortTestApp()
	a.handleRecentKey(runeMsg("o")) // title: r3,r2,r1
	a.handleRecentKey(runeMsg("o")) // artist: r2,r1,r3
	if got := recentSortIDs(a); got != "r2,r1,r3" {
		t.Fatalf("after two sorts = %s", got)
	}
	a.handleRecentKey(runeMsg("u"))
	if got := recentSortIDs(a); got != "r3,r2,r1" {
		t.Fatalf("undo after two sorts = %s, want r3,r2,r1", got)
	}
	if a.recentSort != recentSortRecent {
		t.Fatalf("recentSort = %v, want default after undo", a.recentSort)
	}
}

func TestRecentSortUndoExpiresAfterClear(t *testing.T) {
	a := recentSortTestApp()
	a.handleRecentKey(runeMsg("o"))
	if a.recentSortUndo == nil {
		t.Fatal("sort undo missing")
	}
	// Clear replaces the sort snapshot with the clear snapshot.
	a.handleRecentKey(runeMsg("C"))
	if a.recentSortUndo != nil {
		t.Fatal("clear did not drop sort snapshot")
	}
	if a.undoRecent == nil || a.undoRecent.kind != undoRecentClear {
		t.Fatalf("clear snapshot = %#v", a.undoRecent)
	}
	// u now restores the cleared history, not the pre-sort order.
	a.handleRecentKey(runeMsg("u"))
	if len(a.recentTracks) != 3 {
		t.Fatalf("clear undo failed: %d entries", len(a.recentTracks))
	}
}

func TestRecentSortUndoExpiredByTimeout(t *testing.T) {
	a := recentSortTestApp()
	a.handleRecentKey(runeMsg("o"))
	a.recentSortUndo.expiresAt = time.Now().Add(-time.Second)
	before := recentSortIDs(a)
	a.handleRecentKey(runeMsg("u"))
	if got := recentSortIDs(a); got != before {
		t.Fatalf("expired undo changed order: %s", got)
	}
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("status = %q, want undo_expired", a.statusMsg)
	}
}

func TestRecentSortUndoExpiresAfterRemove(t *testing.T) {
	a := recentSortTestApp()
	a.handleRecentKey(runeMsg("o"))
	a.recentCursor = 0
	a.handleRecentKey(runeMsg("x")) // remove replaces snapshot
	if a.recentSortUndo != nil {
		t.Fatal("remove did not drop sort snapshot")
	}
	if a.undoRecent == nil || a.undoRecent.kind != undoRecentRemove {
		t.Fatalf("remove snapshot = %#v", a.undoRecent)
	}
	a.handleRecentKey(runeMsg("u"))
	if len(a.recentTracks) != 3 {
		t.Fatalf("remove undo failed: %d entries", len(a.recentTracks))
	}
}

func TestTopPlayedSortUndoRestoresCountOrder(t *testing.T) {
	a := topPlayedSortTestApp()
	a.tpCursor = 1 // r2
	before := tpIDs(a)
	a.handleTopPlayedKey(runeMsg("o")) // title: r3,r2,r1
	if got := tpIDs(a); got != "r3,r2,r1" {
		t.Fatalf("after sort = %s", got)
	}
	if a.tpSortUndo == nil {
		t.Fatal("sort did not arm undo")
	}
	a.handleTopPlayedKey(runeMsg("u"))
	if got := tpIDs(a); got != before {
		t.Fatalf("restored order = %s, want %s", got, before)
	}
	if a.tpSort != topPlayedSortCount {
		t.Fatalf("tpSort = %v, want default", a.tpSort)
	}
	if got, ok := a.topPlayedTrackAtCursor(); !ok || got.ID != "r2" {
		t.Fatalf("cursor = %q ok=%v, want r2", got.ID, ok)
	}
	if a.statusMsg != T("sort_restored") {
		t.Fatalf("status = %q", a.statusMsg)
	}
}

func TestTopPlayedSortUndoAndClearShareSlot(t *testing.T) {
	a := topPlayedSortTestApp()
	a.handleTopPlayedKey(runeMsg("o"))
	a.handleTopPlayedKey(runeMsg("C")) // clear replaces sort snapshot
	if a.tpSortUndo != nil {
		t.Fatal("clear did not drop top-played sort snapshot")
	}
	if a.undoTopPlay == nil {
		t.Fatal("clear snapshot missing")
	}
	a.handleTopPlayedKey(runeMsg("u"))
	if len(a.tpEntries) != 3 {
		t.Fatalf("clear undo failed: %d entries", len(a.tpEntries))
	}
	// A sort after a clear replaces the clear snapshot.
	b := topPlayedSortTestApp()
	b.handleTopPlayedKey(runeMsg("C"))
	b.tpEntries = b.tpEntries[:0]
	// Sort is a no-op on empty list, so the clear snapshot stays intact.
	b.handleTopPlayedKey(runeMsg("o"))
	if b.undoTopPlay == nil || b.tpSortUndo != nil {
		t.Fatalf("sort on empty list changed snapshots: clear=%v sort=%v", b.undoTopPlay != nil, b.tpSortUndo != nil)
	}
}

func TestTopPlayedSortUndoExpiresWhenChanged(t *testing.T) {
	a := topPlayedSortTestApp()
	a.handleTopPlayedKey(runeMsg("o"))
	// Simulate external stats refresh reordering entries.
	a.tpEntries[0], a.tpEntries[2] = a.tpEntries[2], a.tpEntries[0]
	before := tpIDs(a)
	a.handleTopPlayedKey(runeMsg("u"))
	if got := tpIDs(a); got != before {
		t.Fatalf("stale sort undo changed order: %s", got)
	}
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("status = %q, want undo_expired", a.statusMsg)
	}
}
