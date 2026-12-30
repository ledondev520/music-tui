package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func recentUndoApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	a, st := newRecentTestApp(t)
	_ = st.RecordPlayAt("t1", time.Unix(6300, 0))
	_ = st.RecordPlayAt("t2", time.Unix(6200, 0))
	_ = st.RecordPlayAt("t3", time.Unix(6100, 0))
	// Newest first: t1, t2, t3.
	a.activeOvl = overlayRecent
	a.Update(a.cmdLoadRecent()())
	if len(a.recentTracks) != 3 {
		t.Fatalf("recent = %d, want 3", len(a.recentTracks))
	}
	return a, st
}

func TestRecentClearUndoRestoresEntriesAndTimes(t *testing.T) {
	a, st := recentUndoApp(t)
	a.recentCursor = 1
	cmd := a.handleRecentKey(runeMsg("C"))
	if cmd == nil {
		t.Fatal("C returned nil")
	}
	cmd()
	if len(a.recentTracks) != 0 {
		t.Fatalf("recent after clear = %d, want 0", len(a.recentTracks))
	}
	undoCmd := a.handleRecentKey(runeMsg("u"))
	if undoCmd == nil {
		t.Fatal("u returned nil")
	}
	undoCmd()
	if len(a.recentTracks) != 3 {
		t.Fatalf("recent after undo = %d, want 3", len(a.recentTracks))
	}
	// Order and timestamps restored.
	if a.recentTracks[0].ID != "t1" || a.recentTracks[1].ID != "t2" || a.recentTracks[2].ID != "t3" {
		t.Fatalf("order = %s,%s,%s", a.recentTracks[0].ID, a.recentTracks[1].ID, a.recentTracks[2].ID)
	}
	if a.recentTimes[0].Unix() != 6300 || a.recentTimes[1].Unix() != 6200 || a.recentTimes[2].Unix() != 6100 {
		t.Fatalf("times = %v", a.recentTimes)
	}
	if !strings.Contains(a.statusMsg, "3") {
		t.Fatalf("status = %q, want restored count", a.statusMsg)
	}
	if a.undoRecent != nil {
		t.Fatal("undo snapshot not consumed")
	}
	// Persisted in the store with original timestamps.
	entries, err := st.RecentTrackEntries(0)
	if err != nil || len(entries) != 3 {
		t.Fatalf("store entries = %d, %v", len(entries), err)
	}
	if entries[0].Track.ID != "t1" || entries[0].PlayedAt.Unix() != 6300 {
		t.Fatalf("store newest = %s @ %v", entries[0].Track.ID, entries[0].PlayedAt)
	}
}

func TestRecentRemoveUndoRestoresPositionAndTime(t *testing.T) {
	a, st := recentUndoApp(t)
	a.recentCursor = 1 // t2
	cmd := a.handleRecentKey(runeMsg("x"))
	if cmd == nil {
		t.Fatal("x returned nil")
	}
	cmd()
	if len(a.recentTracks) != 2 || a.recentTracks[0].ID != "t1" || a.recentTracks[1].ID != "t3" {
		t.Fatalf("after remove = %+v", a.recentTracks)
	}
	undoCmd := a.handleRecentKey(runeMsg("u"))
	if undoCmd == nil {
		t.Fatal("u returned nil")
	}
	undoCmd()
	if len(a.recentTracks) != 3 {
		t.Fatalf("after undo = %d, want 3", len(a.recentTracks))
	}
	if a.recentTracks[1].ID != "t2" {
		t.Fatalf("restored row = %s, want t2 at index 1", a.recentTracks[1].ID)
	}
	if a.recentTimes[1].Unix() != 6200 {
		t.Fatalf("restored time = %v, want 6200", a.recentTimes[1].Unix())
	}
	if !strings.Contains(a.statusMsg, "Blue Moon") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	entries, _ := st.RecentTrackEntries(0)
	if len(entries) != 3 || entries[1].Track.ID != "t2" {
		t.Fatalf("store restored = %+v", entries)
	}
	// Cumulative stats unchanged.
	stat, _ := st.TrackPlayStats("t2")
	if stat.PlayCount != 1 {
		t.Fatalf("stats = %+v", stat)
	}
}

func TestRecentUndoExpiresMissingAndChanged(t *testing.T) {
	a, _ := recentUndoApp(t)
	a.handleRecentKey(runeMsg("u"))
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("no-snapshot status = %q", a.statusMsg)
	}

	b, _ := recentUndoApp(t)
	b.handleRecentKey(runeMsg("C"))
	b.undoRecent.expiresAt = time.Now().Add(-time.Second)
	b.handleRecentKey(runeMsg("u"))
	if b.statusMsg != T("undo_expired") {
		t.Fatalf("expired status = %q", b.statusMsg)
	}
	if len(b.recentTracks) != 0 {
		t.Fatalf("expired undo restored %d entries", len(b.recentTracks))
	}

	// A later play changes the history and voids the clear snapshot.
	c, _ := recentUndoApp(t)
	c.handleRecentKey(runeMsg("C"))
	c.recentTracks = []library.Track{{ID: "t1", Title: "Blue in Green"}}
	c.recentTimes = []time.Time{time.Unix(7000, 0)}
	c.handleRecentKey(runeMsg("u"))
	if c.statusMsg != T("undo_expired") {
		t.Fatalf("changed-history status = %q", c.statusMsg)
	}
}

func TestRecentUndoLatestActionWins(t *testing.T) {
	b, _ := recentUndoApp(t)
	b.handleRecentKey(runeMsg("x")) // remove t1 at cursor 0
	b.recentCursor = 0              // t2
	b.handleRecentKey(runeMsg("x"))
	b.recentCursor = 0 // t3
	b.handleRecentKey(runeMsg("u"))
	// Latest removal (t2) is restored, not t1.
	if len(b.recentTracks) != 2 || b.recentTracks[0].ID != "t2" || b.recentTracks[1].ID != "t3" {
		t.Fatalf("latest-wins restore = %+v", b.recentTracks)
	}
}

func TestRecentUndoFilteredRealRow(t *testing.T) {
	a, _ := recentUndoApp(t)
	a.searchInput.SetValue("t:blue")
	a.applyRecentFilter()
	a.activeOvl = overlayRecent
	a.searchInput.Blur()
	if a.recentViewLen() != 2 || a.recentTrackAt(0).ID != "t1" {
		t.Fatalf("filter view=%d first=%q", a.recentViewLen(), a.recentTrackAt(0).ID)
	}
	a.handleRecentKey(runeMsg("x")) // removes t1
	if len(a.recentTracks) != 2 {
		t.Fatalf("recent = %d", len(a.recentTracks))
	}
	a.handleRecentKey(runeMsg("u"))
	if len(a.recentTracks) != 3 || a.recentTracks[0].ID != "t1" {
		t.Fatalf("filtered undo = %+v", a.recentTracks)
	}
	// Filter must be recomputed against the restored history.
	if a.recentViewLen() != 2 {
		t.Fatalf("filtered view after undo = %d, want 2", a.recentViewLen())
	}
}

func TestRecentUndoKeymapAndREADME(t *testing.T) {
	a := testApp()
	if got, ok := registry.Resolve([]Scope{scopeOverlayRecent, scopeGlobal}, runeMsg("u"), a); !ok || got != actionReplayUndo {
		t.Fatalf("recent u = %q, want replay.undo", got)
	}
	if got, ok := registry.Resolve([]Scope{scopeOverlayQueue, scopeGlobal}, runeMsg("u"), a); !ok || got != actionQueueUndoClear {
		t.Fatalf("queue u = %q, want queue.undo_clear", got)
	}
}
