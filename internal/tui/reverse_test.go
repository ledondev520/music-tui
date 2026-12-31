package tui

import (
	"strings"
	"testing"
	"time"
)

func TestQueueReverseReversesAndUndoRestores(t *testing.T) {
	a := queueUndoApp()
	a.ids = []string{"t1", "t2", "t3"}
	a.cursor = 2
	a.handleQueueKey(runeMsg("V"))
	if got := strings.Join(a.ids, ","); got != "t3,t2,t1" {
		t.Fatalf("reversed = %v, want t3,t2,t1", a.ids)
	}
	if a.cursor != 0 || a.ovlScrollRow != 0 {
		t.Fatalf("cursor/scroll after reverse = %d/%d, want 0/0", a.cursor, a.ovlScrollRow)
	}
	if a.statusMsg != "Reversed 3 queued tracks" && a.statusMsg != "已反转 3 首队列曲目" {
		t.Fatalf("status = %q", a.statusMsg)
	}
	if a.undoClear == nil || a.undoClear.kind != undoQueueReverseOp {
		t.Fatalf("undo snapshot missing: %+v", a.undoClear)
	}
	a.handleQueueKey(runeMsg("u"))
	if got := strings.Join(a.ids, ","); got != "t1,t2,t3" {
		t.Fatalf("restored = %v", a.ids)
	}
	if a.cursor != 2 {
		t.Fatalf("cursor after undo = %d, want 2", a.cursor)
	}
}

func TestQueueReverseIncludesDanglingIDsAndClearsFilter(t *testing.T) {
	a := queueUndoApp()
	a.ids = []string{"t1", "ghost", "t2", "ghost2"}
	a.qQuery = "t1"
	a.qFiltered = []int{0}
	a.cursor = 0
	a.handleQueueKey(runeMsg("V"))
	if got := strings.Join(a.ids, ","); got != "ghost2,t2,ghost,t1" {
		t.Fatalf("reversed = %v", a.ids)
	}
	if a.qQuery != "" || a.qFiltered != nil {
		t.Fatalf("filter not cleared: q=%q f=%v", a.qQuery, a.qFiltered)
	}
}

func TestQueueReverseNoopForShortQueues(t *testing.T) {
	a := queueUndoApp()
	a.ids = []string{"t1"}
	a.cursor = 0
	a.statusMsg = ""
	a.undoClear = nil
	a.handleQueueKey(runeMsg("V"))
	if len(a.ids) != 1 || a.statusMsg != "" || a.undoClear != nil {
		t.Fatalf("single-entry reverse changed state: ids=%v status=%q undo=%+v", a.ids, a.statusMsg, a.undoClear)
	}
	b := queueUndoApp()
	b.ids = nil
	b.statusMsg = ""
	b.handleQueueKey(runeMsg("V"))
	if len(b.ids) != 0 || b.statusMsg != "" {
		t.Fatalf("empty reverse changed state: %v %q", b.ids, b.statusMsg)
	}
}

func TestQueueReverseUndoExpiredAfterModification(t *testing.T) {
	a := queueUndoApp()
	a.handleQueueKey(runeMsg("V"))
	// Another queue mutation changes the expected sequence: undo is expired.
	a.ids = append(a.ids, "t4")
	a.statusMsg = ""
	a.handleQueueKey(runeMsg("u"))
	if got := strings.Join(a.ids, ","); got != "t3,t2,t1,t4" {
		t.Fatalf("expired undo changed queue: %v", a.ids)
	}
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("status = %q, want undo_expired", a.statusMsg)
	}
	// Expiry by time.
	b := queueUndoApp()
	b.handleQueueKey(runeMsg("V"))
	b.undoClear.expiresAt = time.Now().Add(-time.Second)
	b.handleQueueKey(runeMsg("u"))
	if got := strings.Join(b.ids, ","); got != "t3,t2,t1" {
		t.Fatalf("time-expired undo changed queue: %v", b.ids)
	}
}

func TestPlaylistReverseReversesAndUndoRestores(t *testing.T) {
	a, st := playlistDedupeApp(t)
	before := playlistIDs(a.plTracks)
	a.trackCursor = 1
	cmd := a.handlePlaylistTracksKey(runeMsg("V"))
	if cmd == nil {
		t.Fatal("V returned nil command")
	}
	after := playlistIDs(a.plTracks)
	if after != "c,a-flac,b,a-mp3" {
		t.Fatalf("reversed = %s, want c,a-flac,b,a-mp3", after)
	}
	if a.trackCursor != 0 {
		t.Fatalf("cursor after reverse = %d, want 0", a.trackCursor)
	}
	if a.statusMsg != "Reversed 4 tracks" && a.statusMsg != "已反转 4 首曲目" {
		t.Fatalf("status = %q", a.statusMsg)
	}
	if a.undoRemove == nil || a.undoRemove.kind != undoKindOrder {
		t.Fatalf("undo snapshot missing: %+v", a.undoRemove)
	}
	// Persisted order was written back by the returned command.
	_ = cmd()
	pl := a.currentPlaylist()
	stored, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := playlistIDs(stored); got != after {
		t.Fatalf("stored order = %s, want %s", got, after)
	}
	// Undo restores the original order.
	a.handlePlaylistTracksKey(runeMsg("u"))
	if got := playlistIDs(a.plTracks); got != before {
		t.Fatalf("restored = %s, want %s", got, before)
	}
	if a.trackCursor != 1 {
		t.Fatalf("cursor after undo = %d, want 1", a.trackCursor)
	}
}

func TestPlaylistReverseClearsFilterAndNoop(t *testing.T) {
	a, _ := playlistDedupeApp(t)
	a.searchInput.SetValue("Alpha")
	a.applyPlaylistFilter()
	if len(a.plFiltered) == 0 {
		t.Fatalf("filter fixture produced no rows")
	}
	a.handlePlaylistTracksKey(runeMsg("V"))
	if a.plFiltered != nil || a.plSearchQuery != "" {
		t.Fatalf("filter not cleared: %q %v", a.plSearchQuery, a.plFiltered)
	}
	// Single-track playlist is a silent no-op.
	b, _ := playlistDedupeApp(t)
	b.plTracks = b.plTracks[:1]
	b.statusMsg = ""
	b.undoRemove = nil
	b.handlePlaylistTracksKey(runeMsg("V"))
	if len(b.plTracks) != 1 || b.statusMsg != "" || b.undoRemove != nil {
		t.Fatalf("single-track reverse changed state: %v %q %+v", b.plTracks, b.statusMsg, b.undoRemove)
	}
}

func TestReverseKeyBindingsResolve(t *testing.T) {
	a, _ := playlistDedupeApp(t)
	if action, ok := registry.Resolve([]Scope{scopeOverlayQueue, scopeGlobal}, runeMsg("V"), a); !ok || action != actionQueueReverse {
		t.Fatalf("overlay.queue V resolved to %v ok=%v, want queue.reverse", action, ok)
	}
	if action, ok := registry.Resolve([]Scope{scopePlaylistTracks, scopeGlobal}, runeMsg("V"), a); !ok || action != actionPlaylistReverse {
		t.Fatalf("playlist.tracks V resolved to %v ok=%v, want playlist.reverse", action, ok)
	}
	for _, scopes := range [][]Scope{
		{scopeLocalTracks, scopeGlobal},
		{scopePlaylistList, scopeGlobal},
		{scopeOverlayRecent, scopeGlobal},
		{scopeOverlayTopPlayed, scopeGlobal},
	} {
		if action, ok := registry.Resolve(scopes, runeMsg("V"), a); ok && (action == actionQueueReverse || action == actionPlaylistReverse) {
			t.Fatalf("%v resolved V to %s", scopes, action)
		}
	}
}

func TestReverseHelpRowsListed(t *testing.T) {
	a := queueUndoApp()
	for _, tc := range []struct {
		scope  Scope
		action ActionID
	}{
		{scopeOverlayQueue, actionQueueReverse},
		{scopePlaylistTracks, actionPlaylistReverse},
	} {
		if descOf(tc.action) == "" {
			t.Fatalf("%s has no description", tc.action)
		}
		found := false
		for _, sec := range a.helpSectionsRendered(tc.scope) {
			for _, h := range sec.rows {
				if h.action == tc.action && h.key == "V" && h.label != "" {
					found = true
				}
			}
		}
		if !found {
			t.Fatalf("help for %s missing V -> %s row", tc.scope, tc.action)
		}
	}
}
