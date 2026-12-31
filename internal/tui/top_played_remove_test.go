package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/store"
)

func TestTopPlayedRemoveDeletesEntryAndKeepsHistory(t *testing.T) {
	a, st := topPlayedUndoApp(t)
	beforeHistory, _ := st.HistoryCount()
	if len(a.tpEntries) != 3 || a.tpEntries[1].Track.ID != "t2" {
		t.Fatalf("entries = %+v, want t2 at index 1", a.tpEntries)
	}
	// Move to index 1 explicitly: tpEntries are ordered by play count, t2 is
	// the second most played.
	a.tpCursor = 1
	cmd := a.handleTopPlayedKey(runeMsg("x"))
	if cmd == nil {
		t.Fatal("x returned nil")
	}
	cmd()
	if len(a.tpEntries) != 2 {
		t.Fatalf("tpEntries after remove = %d, want 2", len(a.tpEntries))
	}
	for _, e := range a.tpEntries {
		if e.Track.ID == "t2" {
			t.Fatal("t2 still in tpEntries")
		}
	}
	if !strings.Contains(a.statusMsg, "Blue Moon") {
		t.Fatalf("status = %q, want removed title", a.statusMsg)
	}
	if a.activeOvl != overlayTopPlayed {
		t.Fatalf("overlay closed after remove: %v", a.activeOvl)
	}
	// Persisted: t2 stats are gone, others remain.
	if stat, _ := st.TrackPlayStats("t2"); stat.PlayCount != 0 {
		t.Fatalf("t2 stats after remove = %+v, want 0", stat)
	}
	if stat, _ := st.TrackPlayStats("t1"); stat.PlayCount != 3 {
		t.Fatalf("t1 stats after remove = %+v, want 3", stat)
	}
	if after, _ := st.HistoryCount(); after != beforeHistory {
		t.Fatalf("history count changed: %d -> %d", beforeHistory, after)
	}
}

func TestTopPlayedRemoveUndoRestoresInPlace(t *testing.T) {
	a, st := topPlayedUndoApp(t)
	a.tpCursor = 1 // t2
	before := append([]store.PlayStatEntry(nil), a.tpEntries...)
	cmd := a.handleTopPlayedKey(runeMsg("x"))
	if cmd == nil {
		t.Fatal("x returned nil")
	}
	cmd()
	if a.undoTopPlay == nil || a.undoTopPlay.kind != undoTopPlayedRemove {
		t.Fatalf("undo snapshot = %+v, want remove", a.undoTopPlay)
	}
	undoCmd := a.handleTopPlayedKey(runeMsg("u"))
	if undoCmd == nil {
		t.Fatal("u returned nil")
	}
	undoCmd()
	if len(a.tpEntries) != 3 {
		t.Fatalf("tpEntries after undo = %d, want 3", len(a.tpEntries))
	}
	for i := range before {
		if a.tpEntries[i].Track.ID != before[i].Track.ID ||
			a.tpEntries[i].PlayCount != before[i].PlayCount ||
			!a.tpEntries[i].LastPlayedAt.Equal(before[i].LastPlayedAt) {
			t.Fatalf("entry %d = %+v, want %+v", i, a.tpEntries[i], before[i])
		}
	}
	if a.tpCursor != 1 {
		t.Fatalf("cursor after undo = %d, want 1", a.tpCursor)
	}
	if !strings.Contains(a.statusMsg, "Blue Moon") {
		t.Fatalf("undo status = %q", a.statusMsg)
	}
	if stat, _ := st.TrackPlayStats("t2"); stat.PlayCount != 2 {
		t.Fatalf("restored t2 stats = %+v, want 2", stat)
	}
}

func TestTopPlayedRemoveFilteredAndEmptyNoop(t *testing.T) {
	a, _ := topPlayedUndoApp(t)
	a.searchInput.SetValue("t:blue")
	a.applyTopPlayedFilter()
	a.activeOvl = overlayTopPlayed
	a.searchInput.Blur()
	if a.topPlayedViewLen() != 2 {
		t.Fatalf("filtered view = %d, want 2", a.topPlayedViewLen())
	}
	a.tpCursor = 1 // t2 (second blue row)
	if a.topPlayedAt(1).Track.ID != "t2" {
		t.Fatalf("filtered row 1 = %q, want t2", a.topPlayedAt(1).Track.ID)
	}
	a.handleTopPlayedKey(runeMsg("x"))
	if len(a.tpEntries) != 2 || a.topPlayedViewLen() != 1 {
		t.Fatalf("after filtered remove entries=%d view=%d, want 2/1", len(a.tpEntries), a.topPlayedViewLen())
	}
	if a.topPlayedAt(0).Track.ID != "t1" {
		t.Fatalf("filtered row 0 = %q, want t1", a.topPlayedAt(0).Track.ID)
	}
	if a.tpCursor != 0 {
		t.Fatalf("cursor after filtered remove = %d, want 0 (clamped)", a.tpCursor)
	}

	b, _ := topPlayedUndoApp(t)
	b.tpEntries = nil
	b.tpFiltered = nil
	b.statusMsg = ""
	b.undoTopPlay = nil
	if cmd := b.handleTopPlayedKey(runeMsg("x")); cmd != nil {
		t.Fatal("x on empty stats returned a command")
	}
	if b.statusMsg != "" || b.undoTopPlay != nil {
		t.Fatalf("empty remove changed state: status=%q undo=%+v", b.statusMsg, b.undoTopPlay)
	}
}

func TestTopPlayedRemoveUndoExpiresAfterModification(t *testing.T) {
	a, _ := topPlayedUndoApp(t)
	a.handleTopPlayedKey(runeMsg("x"))
	a.tpEntries = append(a.tpEntries, store.PlayStatEntry{Track: a.tracks[2], PlayCount: 9, LastPlayedAt: time.Now()})
	a.statusMsg = ""
	a.handleTopPlayedKey(runeMsg("u"))
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("modified stats status = %q, want undo expired", a.statusMsg)
	}
	if len(a.tpEntries) != 3 {
		t.Fatalf("modified stats changed by undo: %d", len(a.tpEntries))
	}

	b, _ := topPlayedUndoApp(t)
	b.handleTopPlayedKey(runeMsg("x"))
	b.undoTopPlay.expiresAt = time.Now().Add(-time.Second)
	b.handleTopPlayedKey(runeMsg("u"))
	if b.statusMsg != T("undo_expired") || len(b.tpEntries) != 2 {
		t.Fatalf("expired undo: status=%q entries=%d", b.statusMsg, len(b.tpEntries))
	}
}

func TestTopPlayedRemoveKeyBinding(t *testing.T) {
	a, _ := topPlayedUndoApp(t)
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("x"), a); !ok || got != actionTopPlayedRemove {
		t.Fatalf("x in top-played = %q, want %s", got, actionTopPlayedRemove)
	}
	if got, ok := registry.Resolve([]Scope{scopeOverlayQueue, scopeGlobal}, runeMsg("x"), a); !ok || got != actionQueueRemove {
		t.Fatalf("x in queue = %q, want %s", got, actionQueueRemove)
	}
	if got, ok := registry.Resolve([]Scope{scopeOverlayRecent, scopeGlobal}, runeMsg("x"), a); !ok || got != actionReplayRemove {
		t.Fatalf("x in recent = %q, want %s", got, actionReplayRemove)
	}
	hints := a.footerHints(scopeOverlayTopPlayed)
	if len(hints) != 5 {
		t.Fatalf("top-played footer = %d hints, want 5", len(hints))
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Remove track play statistics") {
		t.Fatal("README key table missing top_played.remove")
	}
}
