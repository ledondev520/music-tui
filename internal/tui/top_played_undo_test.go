package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/store"
)

func topPlayedUndoApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	a, st := newTopPlayedApp(t)
	openTopPlayed(t, a)
	if len(a.tpEntries) != 3 {
		t.Fatalf("tpEntries = %d, want 3", len(a.tpEntries))
	}
	return a, st
}

func TestTopPlayedClearUndoRestoresStats(t *testing.T) {
	a, st := topPlayedUndoApp(t)
	before, _ := st.TopPlayedTracks(0)
	a.tpCursor = 1
	clearCmd := a.handleTopPlayedKey(runeMsg("C"))
	if clearCmd == nil {
		t.Fatal("C returned nil")
	}
	clearCmd()
	if len(a.tpEntries) != 0 {
		t.Fatalf("tpEntries after clear = %d", len(a.tpEntries))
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
	if !strings.Contains(a.statusMsg, "3") {
		t.Fatalf("status = %q, want restored count", a.statusMsg)
	}
	after, err := st.TopPlayedTracks(0)
	if err != nil || len(after) != 3 || after[0].PlayCount != before[0].PlayCount {
		t.Fatalf("persisted stats = %+v, %v", after, err)
	}
	// Play history untouched.
	if n, _ := st.HistoryCount(); n < 3 {
		t.Fatalf("history count = %d, want >= 3", n)
	}
}

func TestTopPlayedUndoExpiresMissingAndChanged(t *testing.T) {
	a, _ := topPlayedUndoApp(t)
	a.handleTopPlayedKey(runeMsg("u"))
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("no-snapshot status = %q", a.statusMsg)
	}

	b, _ := topPlayedUndoApp(t)
	b.handleTopPlayedKey(runeMsg("C"))
	b.undoTopPlay.expiresAt = time.Now().Add(-time.Second)
	b.handleTopPlayedKey(runeMsg("u"))
	if b.statusMsg != T("undo_expired") {
		t.Fatalf("expired status = %q", b.statusMsg)
	}
	if len(b.tpEntries) != 0 {
		t.Fatalf("expired undo restored %d entries", len(b.tpEntries))
	}

	// New statistics arriving (a play after clear) invalidate the snapshot.
	c, _ := topPlayedUndoApp(t)
	c.handleTopPlayedKey(runeMsg("C"))
	c.Update(topPlayedLoadedMsg{entries: []store.PlayStatEntry{{Track: c.tracks[0], PlayCount: 1, LastPlayedAt: time.Now()}}})
	c.handleTopPlayedKey(runeMsg("u"))
	if c.statusMsg != T("undo_expired") {
		t.Fatalf("changed-stats status = %q", c.statusMsg)
	}
	if len(c.tpEntries) != 1 {
		t.Fatalf("new stats replaced: %+v", c.tpEntries)
	}
}

func TestTopPlayedUndoUnderFilter(t *testing.T) {
	a, _ := topPlayedUndoApp(t)
	a.searchInput.SetValue("t:blue")
	a.applyTopPlayedFilter()
	a.activeOvl = overlayTopPlayed
	a.searchInput.Blur()
	if a.topPlayedViewLen() != 2 {
		t.Fatalf("filtered view = %d, want 2", a.topPlayedViewLen())
	}
	a.tpCursor = 1
	a.handleTopPlayedKey(runeMsg("C"))
	if len(a.tpEntries) != 0 || a.tpQuery != "" {
		t.Fatalf("clear did not reset stats/filter: %d %q", len(a.tpEntries), a.tpQuery)
	}
	a.handleTopPlayedKey(runeMsg("u"))
	if len(a.tpEntries) != 3 {
		t.Fatalf("undo restored %d entries, want 3", len(a.tpEntries))
	}
	if a.tpCursor != 1 {
		t.Fatalf("cursor = %d, want 1", a.tpCursor)
	}
}

func TestTopPlayedUndoKeymapAndREADME(t *testing.T) {
	a := testApp()
	if got, ok := registry.Resolve([]Scope{scopeOverlayTopPlayed, scopeGlobal}, runeMsg("u"), a); !ok || got != actionTopPlayedUndoClear {
		t.Fatalf("top played u = %q, want top_played.undo_clear", got)
	}
	if got, ok := registry.Resolve([]Scope{scopeOverlayRecent, scopeGlobal}, runeMsg("u"), a); !ok || got != actionReplayUndo {
		t.Fatalf("recent u = %q, want replay.undo", got)
	}
}
