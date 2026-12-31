package tui

import (
	"strings"
	"testing"
	"time"
)

func TestQueuePruneRemovesMissingAndUndoRestores(t *testing.T) {
	a := queueUndoApp()
	a.ids = []string{"t1", "ghost", "t2", "ghost2"}
	a.cursor = 2 // t2
	a.handleQueueKey(runeMsg("X"))
	if got := strings.Join(a.ids, ","); got != "t1,t2" {
		t.Fatalf("pruned = %v, want t1,t2", a.ids)
	}
	if a.cursor != 1 {
		t.Fatalf("cursor after prune = %d, want 1 (clamped to last)", a.cursor)
	}
	if a.statusMsg != "Removed 2 missing tracks from the queue" && a.statusMsg != "已移除 2 条缺失队列曲目" {
		t.Fatalf("status = %q", a.statusMsg)
	}
	if a.undoClear == nil || a.undoClear.kind != undoQueuePruneOp {
		t.Fatalf("undo snapshot missing: %+v", a.undoClear)
	}
	a.handleQueueKey(runeMsg("u"))
	if got := strings.Join(a.ids, ","); got != "t1,ghost,t2,ghost2" {
		t.Fatalf("restored = %v", a.ids)
	}
	if a.cursor != 2 {
		t.Fatalf("cursor after undo = %d, want 2", a.cursor)
	}
}

func TestQueuePruneClearsFilterAndLocalizes(t *testing.T) {
	old := ActiveLang()
	defer SetLang(old)
	SetLang(LangZH)
	a := queueUndoApp()
	a.ids = []string{"ghost", "t1", "ghost2"}
	a.qQuery = "t1"
	a.qFiltered = []int{1}
	a.cursor = 0
	a.handleQueueKey(runeMsg("X"))
	if got := strings.Join(a.ids, ","); got != "t1" {
		t.Fatalf("pruned = %v", a.ids)
	}
	if a.qQuery != "" || a.qFiltered != nil {
		t.Fatalf("filter not cleared: q=%q f=%v", a.qQuery, a.qFiltered)
	}
	if a.statusMsg != "已移除 2 条缺失队列曲目" {
		t.Fatalf("zh status = %q", a.statusMsg)
	}
}

func TestQueuePruneNoopWithoutMissing(t *testing.T) {
	a := queueUndoApp()
	a.ids = []string{"t1", "t2"}
	a.statusMsg = ""
	a.undoClear = nil
	a.handleQueueKey(runeMsg("X"))
	if strings.Join(a.ids, ",") != "t1,t2" || a.statusMsg != "" || a.undoClear != nil {
		t.Fatalf("noop changed state: ids=%v status=%q undo=%+v", a.ids, a.statusMsg, a.undoClear)
	}
	b := queueUndoApp()
	b.ids = nil
	b.statusMsg = ""
	b.handleQueueKey(runeMsg("X"))
	if len(b.ids) != 0 || b.statusMsg != "" {
		t.Fatalf("empty prune changed state: %v %q", b.ids, b.statusMsg)
	}
}

func TestQueuePruneUndoExpiresAfterModification(t *testing.T) {
	a := queueUndoApp()
	a.ids = []string{"t1", "ghost", "t2"}
	a.handleQueueKey(runeMsg("X"))
	a.ids = append(a.ids, "t3")
	a.statusMsg = ""
	a.handleQueueKey(runeMsg("u"))
	if got := strings.Join(a.ids, ","); got != "t1,t2,t3" {
		t.Fatalf("expired undo changed queue: %v", a.ids)
	}
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("status = %q, want undo_expired", a.statusMsg)
	}
	b := queueUndoApp()
	b.ids = []string{"t1", "ghost", "t2"}
	b.handleQueueKey(runeMsg("X"))
	b.undoClear.expiresAt = time.Now().Add(-time.Second)
	b.handleQueueKey(runeMsg("u"))
	if got := strings.Join(b.ids, ","); got != "t1,t2" {
		t.Fatalf("time-expired undo changed queue: %v", b.ids)
	}
}

func TestQueuePruneKeyBindingResolves(t *testing.T) {
	a := queueUndoApp()
	if action, ok := registry.Resolve([]Scope{scopeOverlayQueue, scopeGlobal}, runeMsg("X"), a); !ok || action != actionQueuePrune {
		t.Fatalf("overlay.queue X resolved to %v ok=%v, want queue.prune", action, ok)
	}
	for _, scopes := range [][]Scope{
		{scopeLocalTracks, scopeGlobal},
		{scopePlaylistList, scopeGlobal},
		{scopeOverlayRecent, scopeGlobal},
		{scopeOverlayTopPlayed, scopeGlobal},
	} {
		if action, ok := registry.Resolve(scopes, runeMsg("X"), a); ok && action == actionQueuePrune {
			t.Fatalf("%v resolved X to queue.prune", scopes)
		}
	}
	if descOf(actionQueuePrune) == "" {
		t.Fatal("queue.prune has no description")
	}
	found := false
	for _, sec := range a.helpSectionsRendered(scopeOverlayQueue) {
		for _, h := range sec.rows {
			if h.action == actionQueuePrune && h.key == "X" && h.label != "" {
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("queue overlay help missing X -> queue.prune row")
	}
}
