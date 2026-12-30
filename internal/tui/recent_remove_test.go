package tui

import (
	"strings"
	"testing"
	"time"
)

func TestRecentRemoveKeyDeletesEntryAndKeepsStats(t *testing.T) {
	a, st := newRecentTestApp(t)
	_ = st.RecordPlayAt("t1", time.Unix(6300, 0))
	_ = st.RecordPlayAt("t2", time.Unix(6200, 0))
	_ = st.RecordPlayAt("t3", time.Unix(6100, 0))
	_ = st.RecordPlayAt("t2", time.Unix(6400, 0)) // t2 newest, played twice
	a.handleKey(runeMsg("5"))
	a.Update(a.cmdLoadRecent()())
	if len(a.recentTracks) != 3 {
		t.Fatalf("recent = %d, want 3", len(a.recentTracks))
	}
	// Cursor on second row (t1).
	a.recentCursor = 1
	if a.recentTracks[1].ID != "t1" {
		t.Fatalf("setup row = %q, want t1", a.recentTracks[1].ID)
	}
	cmd := a.handleRecentKey(runeMsg("x"))
	if cmd == nil {
		t.Fatal("x returned nil")
	}
	cmd()
	if len(a.recentTracks) != 2 {
		t.Fatalf("recent after remove = %d, want 2", len(a.recentTracks))
	}
	for _, tr := range a.recentTracks {
		if tr.ID == "t1" {
			t.Fatal("t1 still in recentTracks")
		}
	}
	if len(a.recentTimes) != 2 {
		t.Fatalf("recentTimes = %d, want 2 (parallel)", len(a.recentTimes))
	}
	if !strings.Contains(a.statusMsg, "Removed") || !strings.Contains(a.statusMsg, "Blue in Green") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	if a.activeOvl != overlayRecent {
		t.Fatalf("overlay closed after remove: %v", a.activeOvl)
	}
	// Persisted: store history no longer has t1.
	recent, _ := st.RecentTracks(0)
	if len(recent) != 2 {
		t.Fatalf("store recent = %d, want 2", len(recent))
	}
	// Stats for t1 remain.
	stat, _ := st.TrackPlayStats("t1")
	if stat.PlayCount != 1 {
		t.Fatalf("stats = %+v, want count 1", stat)
	}
}

func TestRecentRemoveFilteredRealRow(t *testing.T) {
	a, st := newRecentTestApp(t)
	_ = st.RecordPlayAt("t1", time.Unix(6300, 0))
	_ = st.RecordPlayAt("t2", time.Unix(6200, 0))
	_ = st.RecordPlayAt("t3", time.Unix(6400, 0))
	a.handleKey(runeMsg("5"))
	a.Update(a.cmdLoadRecent()())
	// Filter to rows whose title contains "blue": t1 (Blue in Green) then
	// t2 (Blue Moon) by latest play time (t1 recorded at 6300 > t2 at 6200);
	// t3 (Autumn Leaves) is hidden.
	a.searchInput.SetValue("t:blue")
	a.applyRecentFilter()
	if a.recentViewLen() != 2 || a.recentTrackAt(0).ID != "t1" {
		t.Fatalf("filter view=%d first=%q", a.recentViewLen(), a.recentTrackAt(0).ID)
	}
	a.activeOvl = overlayRecent
	a.searchInput.Blur()
	a.handleRecentKey(runeMsg("x"))
	// t2 (real row under the filtered cursor) is gone; t3 stays in history
	// but remains hidden by the filter.
	ids := make([]string, 0, len(a.recentTracks))
	for _, tr := range a.recentTracks {
		ids = append(ids, tr.ID)
	}
	if strings.Join(ids, ",") != "t3,t2" {
		t.Fatalf("recent after filtered remove = %v, want [t3 t2]", ids)
	}
	if a.recentViewLen() != 1 || a.recentTrackAt(0).ID != "t2" {
		t.Fatalf("filter after remove view=%d first=%q, want t2", a.recentViewLen(), a.recentTrackAt(0).ID)
	}
	if a.activeOvl != overlayRecent {
		t.Fatalf("overlay closed: %v", a.activeOvl)
	}
}

func TestRecentRemoveEmptyNoop(t *testing.T) {
	a, _ := newRecentTestApp(t)
	a.handleKey(runeMsg("5"))
	a.Update(a.cmdLoadRecent()())
	if cmd := a.handleRecentKey(runeMsg("x")); cmd != nil {
		t.Fatal("x on empty history returned a command")
	}
	if a.statusMsg != "" {
		t.Fatalf("status on empty remove = %q", a.statusMsg)
	}
}

func TestRecentRemoveKeymapAndFooter(t *testing.T) {
	a, st := newRecentTestApp(t)
	_ = st.RecordPlayAt("t1", time.Unix(6300, 0))
	a.handleKey(runeMsg("5"))
	a.Update(a.cmdLoadRecent()())
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("x"), a); !ok || got != actionReplayRemove {
		t.Fatalf("x in recent overlay resolved to %q, want %s", got, actionReplayRemove)
	}
	hints := a.footerHints(scopeOverlayRecent)
	want := []ActionID{actionReplayPlaySel, actionQueueAppend, actionReplayRemove, actionReplayClear, actionReplayClose}
	if len(hints) != len(want) {
		t.Fatalf("footer = %d hints, want %d: %+v", len(hints), len(want), hints)
	}
	for i := range want {
		if hints[i].action != want[i] {
			t.Errorf("footer[%d] = %s, want %s", i, hints[i].action, want[i])
		}
	}
	// Like remains resolvable in the scope even though it left the footer.
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("L"), a); !ok || got != actionLike {
		t.Fatalf("L resolved to %q, want %s", got, actionLike)
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Remove from history") {
		t.Fatal("README key table missing Remove from history")
	}
}
