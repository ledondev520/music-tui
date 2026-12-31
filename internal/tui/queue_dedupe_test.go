package tui

import (
	"strings"
	"testing"
	"time"
)

func queueDedupeApp() *App {
	a := queueUndoApp()
	return a
}

func TestQueueDedupeKeepsFirstAndUndoRestores(t *testing.T) {
	a := queueDedupeApp()
	a.ids = []string{"t1", "t2", "t1", "t3", "t2"}
	a.cursor = 3
	a.handleQueueKey(runeMsg("D"))
	if got := strings.Join(a.ids, ","); got != "t1,t2,t3" {
		t.Fatalf("deduped = %v, want t1,t2,t3", a.ids)
	}
	if a.cursor != 0 {
		t.Fatalf("cursor after dedupe = %d, want 0", a.cursor)
	}
	if a.statusMsg != "Removed 2 duplicate tracks from the queue" && a.statusMsg != "已移除 2 条重复队列曲目" {
		t.Fatalf("status = %q", a.statusMsg)
	}
	if a.undoClear == nil || a.undoClear.kind != undoQueueDedupeOp {
		t.Fatalf("undo snapshot missing: %+v", a.undoClear)
	}
	a.handleQueueKey(runeMsg("u"))
	if got := strings.Join(a.ids, ","); got != "t1,t2,t1,t3,t2" {
		t.Fatalf("restored = %v", a.ids)
	}
	if a.cursor != 3 {
		t.Fatalf("cursor after undo = %d, want 3", a.cursor)
	}
}

func TestQueueDedupeKeepsDanglingIDsAndLocalizedStatus(t *testing.T) {
	old := ActiveLang()
	defer SetLang(old)
	SetLang(LangZH)
	a := queueDedupeApp()
	a.ids = []string{"t1", "ghost", "t1", "ghost", "t3"}
	a.handleQueueKey(runeMsg("D"))
	if got := strings.Join(a.ids, ","); got != "t1,ghost,t3" {
		t.Fatalf("deduped = %v", a.ids)
	}
	if a.statusMsg != "已移除 2 条重复队列曲目" {
		t.Fatalf("zh status = %q", a.statusMsg)
	}
}

func TestQueueDedupeNoopWithoutDuplicates(t *testing.T) {
	a := queueDedupeApp()
	a.ids = []string{"t1", "t2", "t3"}
	a.statusMsg = ""
	a.undoClear = nil
	a.handleQueueKey(runeMsg("D"))
	if got := strings.Join(a.ids, ","); got != "t1,t2,t3" || a.statusMsg != "" || a.undoClear != nil {
		t.Fatalf("noop changed state: ids=%v status=%q undo=%+v", a.ids, a.statusMsg, a.undoClear)
	}
	b := queueDedupeApp()
	b.ids = []string{"t1"}
	b.statusMsg = ""
	b.handleQueueKey(runeMsg("D"))
	if len(b.ids) != 1 || b.statusMsg != "" {
		t.Fatalf("single-entry dedupe changed state: %v %q", b.ids, b.statusMsg)
	}
	c := queueDedupeApp()
	c.ids = nil
	c.handleQueueKey(runeMsg("D"))
	if len(c.ids) != 0 {
		t.Fatalf("empty dedupe changed queue: %v", c.ids)
	}
}

func TestQueueDedupeClearsFilter(t *testing.T) {
	a := queueDedupeApp()
	a.ids = []string{"t1", "t2", "t1"}
	a.qQuery = "t1"
	a.qFiltered = []int{0, 2}
	a.searchInput.SetValue("t1")
	a.handleQueueKey(runeMsg("D"))
	if a.qQuery != "" || a.qFiltered != nil || a.searchInput.Value() != "" {
		t.Fatalf("filter not cleared: %q %v %q", a.qQuery, a.qFiltered, a.searchInput.Value())
	}
	if a.queueViewLen() != 2 {
		t.Fatalf("view len = %d, want 2", a.queueViewLen())
	}
}

func TestQueueDedupeUndoExpiredAfterChange(t *testing.T) {
	a := queueDedupeApp()
	a.ids = []string{"t1", "t2", "t1"}
	a.handleQueueKey(runeMsg("D"))
	a.enqueue("t3", false)
	a.handleQueueKey(runeMsg("u"))
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("changed-queue status = %q", a.statusMsg)
	}
	if got := strings.Join(a.ids, ","); got != "t1,t2,t3" {
		t.Fatalf("queue after changed undo = %v", a.ids)
	}

	b := queueDedupeApp()
	b.ids = []string{"t1", "t2", "t1"}
	b.handleQueueKey(runeMsg("D"))
	b.undoClear.expiresAt = time.Now().Add(-time.Second)
	b.handleQueueKey(runeMsg("u"))
	if b.statusMsg != T("undo_expired") {
		t.Fatalf("expired status = %q", b.statusMsg)
	}
}

func TestQueueDedupeKeymapAndHelp(t *testing.T) {
	a := testApp()
	if got, ok := registry.Resolve([]Scope{scopeOverlayQueue, scopeGlobal}, runeMsg("D"), a); !ok || got != actionQueueDedupe {
		t.Fatalf("queue D = %q, want queue.dedupe", got)
	}
	for _, scopes := range [][]Scope{
		{scopeLocalTracks, scopeTracklist, scopeGlobal},
		{scopePlaylistTracks, scopeTracklist, scopeGlobal},
		{scopeGroup, scopeGlobal},
	} {
		if got, ok := registry.Resolve(scopes, runeMsg("D"), a); ok && got == actionQueueDedupe {
			t.Fatalf("scopes %v resolved D to queue.dedupe", scopes)
		}
	}
	if descOf(actionQueueDedupe) == "" {
		t.Fatal("queue.dedupe has no description")
	}
	// The queue overlay help sections list the binding text and description.
	found := false
	for _, sec := range a.helpSectionsRendered(scopeOverlayQueue) {
		for _, h := range sec.rows {
			if h.action == actionQueueDedupe && h.key == "D" && h.label != "" {
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("queue overlay help missing D -> queue.dedupe row")
	}
}
