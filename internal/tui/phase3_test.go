package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
)

func TestQueueEnqueueDedupes(t *testing.T) {
	a := &App{}
	if !a.enqueue("1", true) {
		t.Fatal("enqueue next failed")
	}
	if !a.enqueue("2", false) {
		t.Fatal("enqueue back failed")
	}
	if a.enqueue("1", true) {
		t.Fatal("duplicate enqueue succeeded")
	}
	if len(a.ids) != 2 || a.ids[0] != "1" || a.ids[1] != "2" {
		t.Fatalf("queue = %v, want [1 2]", a.ids)
	}
}

func TestPopPlayableQueueSkipsMissing(t *testing.T) {
	a := &App{LibraryState: LibraryState{tracks: []library.Track{{ID: "2"}}}}
	a.ids = []string{"missing", "2"}
	if got := a.popPlayableQueueID(); got != "2" {
		t.Fatalf("popped %q, want 2", got)
	}
	if len(a.ids) != 0 {
		t.Fatalf("queue not drained: %v", a.ids)
	}
	if got := a.popPlayableQueueID(); got != "" {
		t.Fatalf("empty queue popped %q", got)
	}
}

func TestAdvanceTakesQueueBeforePlayMode(t *testing.T) {
	a := testApp(
		library.Track{ID: "1", Title: "one"},
		library.Track{ID: "2", Title: "two"},
	)
	a.playMode = playModeSingle
	a.currentTrack = &a.tracks[0]
	a.ids = []string{"2"}

	cmd := a.cmdAdvance()
	if cmd == nil {
		t.Fatal("cmdAdvance returned nil with a queued track")
	}
	if len(a.ids) != 0 {
		t.Fatalf("queue = %v, want empty after advance", a.ids)
	}
}

func TestAdvanceFallsBackWhenQueueEmpty(t *testing.T) {
	a := testApp(
		library.Track{ID: "1", Title: "one"},
		library.Track{ID: "2", Title: "two"},
	)
	a.playMode = playModeSingle
	a.currentTrack = &a.tracks[0]

	if cmd := a.cmdAdvance(); cmd == nil {
		t.Fatal("cmdAdvance returned nil with an empty queue")
	}
	if len(a.ids) != 0 {
		t.Fatalf("queue = %v, want empty", a.ids)
	}
}

func TestQueuePlayByIDKeepsFilteredList(t *testing.T) {
	a := testApp(
		library.Track{ID: "1", Title: "one"},
		library.Track{ID: "2", Title: "two"},
	)
	before := append([]int(nil), a.filteredIdxs...)
	a.cmdPlayTrackByID("2")
	if len(a.filteredIdxs) != len(before) {
		t.Fatalf("filteredIdxs changed: %v -> %v", before, a.filteredIdxs)
	}
}

func TestQueueOverlayKeys(t *testing.T) {
	a := &App{QueueState: QueueState{ids: []string{"1", "2", "3"}}}
	a.handleQueueKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")})
	if len(a.ids) != 2 || a.ids[0] != "2" {
		t.Fatalf("queue after remove = %v", a.ids)
	}
	a.cursor = 5
	a.handleQueueKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")})
	if a.cursor != 0 {
		t.Fatalf("cursor after clamp = %d, want 0", a.cursor)
	}
	a.handleQueueKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("C")})
	if len(a.ids) != 0 {
		t.Fatalf("queue after clear = %v", a.ids)
	}
	a.activeOvl = overlayQueue
	a.handleQueueKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayNone {
		t.Fatal("Esc did not close the queue overlay")
	}
}

func TestQueueSurvivesTabSwitch(t *testing.T) {
	a := testApp()
	a.ids = []string{"1"}
	a.activeTab = tabPlaylist
	a.activeTab = tabLocal
	if len(a.ids) != 1 {
		t.Fatal("queue was cleared by a tab switch")
	}
}

func TestQueueOverlayRendersEmptyAndItems(t *testing.T) {
	a := &App{W: 100, H: 30}
	if out := a.renderQueueOverlay(); !strings.Contains(out, T("queue_empty")) {
		t.Fatalf("empty queue overlay missing empty hint:\n%s", out)
	}
	a.tracks = []library.Track{{ID: "1", Title: "one", Artist: "A"}}
	a.ids = []string{"1"}
	if out := a.renderQueueOverlay(); !strings.Contains(out, "one") {
		t.Fatalf("queue overlay missing track title:\n%s", out)
	}
}

func TestQueueCountChipRendered(t *testing.T) {
	a := &App{W: 120, H: 30, activeTab: tabLocal}
	a.ids = []string{"1", "2"}
	out := a.renderStatusBar()
	if !strings.Contains(out, fmt.Sprintf(T("queue_count"), 2)) {
		t.Fatalf("status bar missing queue chip:\n%s", out)
	}
}

func TestQueueOverlayPageNavigation(t *testing.T) {
	ids := make([]string, 0, 40)
	for i := 0; i < 40; i++ {
		ids = append(ids, fmt.Sprintf("%d", i))
	}
	a := &App{W: 100, H: 20}
	a.ids = ids
	page := a.overlayBodyAvail()
	if page < 1 {
		t.Fatalf("overlayBodyAvail = %d, want >= 1", page)
	}

	a.handleQueueKey(tea.KeyMsg{Type: tea.KeyPgDown})
	if a.cursor != page {
		t.Fatalf("PgDn cursor = %d, want %d", a.cursor, page)
	}
	if a.ovlScrollRow == 0 {
		t.Fatal("PgDn did not scroll the overlay body")
	}
	a.handleQueueKey(tea.KeyMsg{Type: tea.KeyPgUp})
	if a.cursor != 0 {
		t.Fatalf("PgUp cursor = %d, want 0", a.cursor)
	}
	a.handleQueueKey(tea.KeyMsg{Type: tea.KeyPgUp})
	if a.cursor != 0 {
		t.Fatalf("PgUp past top = %d, want 0", a.cursor)
	}
	for i := 0; i < 10; i++ {
		a.handleQueueKey(tea.KeyMsg{Type: tea.KeyPgDown})
	}
	if a.cursor != len(a.ids)-1 {
		t.Fatalf("PgDn past bottom = %d, want %d", a.cursor, len(a.ids)-1)
	}
	// Ctrl+D / Ctrl+U are the alternate bindings.
	a.cursor = 0
	a.handleQueueKey(tea.KeyMsg{Type: tea.KeyCtrlD})
	if a.cursor != page {
		t.Fatalf("Ctrl+D cursor = %d, want %d", a.cursor, page)
	}
	a.handleQueueKey(tea.KeyMsg{Type: tea.KeyCtrlU})
	if a.cursor != 0 {
		t.Fatalf("Ctrl+U cursor = %d, want 0", a.cursor)
	}
}

func TestQueueMoveKeysSwapAndFollowCursor(t *testing.T) {
	a := testApp(
		library.Track{ID: "a", Title: "a"},
		library.Track{ID: "b", Title: "b"},
		library.Track{ID: "c", Title: "c"},
	)
	a.ids = []string{"a", "b", "c"}
	a.cursor = 0
	a.activeOvl = overlayQueue
	a.W, a.H = 80, 30

	a.handleQueueKey(keyMsg("J"))
	if got := strings.Join(a.ids, ""); got != "bac" || a.cursor != 1 {
		t.Fatalf("after J: ids=%v cursor=%d, want bac/1", a.ids, a.cursor)
	}
	a.handleQueueKey(keyMsg("K"))
	if got := strings.Join(a.ids, ""); got != "abc" || a.cursor != 0 {
		t.Fatalf("after K: ids=%v cursor=%d, want abc/0", a.ids, a.cursor)
	}
	// Boundary moves are no-ops.
	a.handleQueueKey(keyMsg("K"))
	if got := strings.Join(a.ids, ""); got != "abc" || a.cursor != 0 {
		t.Fatalf("K at top changed queue: %v cursor=%d", a.ids, a.cursor)
	}
	a.cursor = 2
	a.handleQueueKey(keyMsg("J"))
	if got := strings.Join(a.ids, ""); got != "abc" || a.cursor != 2 {
		t.Fatalf("J at bottom changed queue: %v cursor=%d", a.ids, a.cursor)
	}
}

func TestQueueFooterHidesMoveForShortQueue(t *testing.T) {
	hasMove := func(hints []keyHint) bool {
		for _, h := range hints {
			if h.action == actionQueueMoveDown || h.action == actionQueueMoveUp {
				return true
			}
		}
		return false
	}
	a := testApp()
	if hasMove(a.footerHints(scopeOverlayQueue)) {
		t.Fatal("empty queue footer offers move")
	}
	a.ids = []string{"a"}
	if hasMove(a.footerHints(scopeOverlayQueue)) {
		t.Fatal("single-item queue footer offers move")
	}
	a.ids = []string{"a", "b"}
	if !hasMove(a.footerHints(scopeOverlayQueue)) {
		t.Fatal("multi-item queue footer missing move hint")
	}
}

func TestQueuePlaySelectedConsumesPrefix(t *testing.T) {
	a := testApp(
		library.Track{ID: "a", Title: "a"},
		library.Track{ID: "b", Title: "b"},
		library.Track{ID: "c", Title: "c"},
	)
	a.ids = []string{"a", "b", "c"}
	a.cursor = 1
	a.activeOvl = overlayQueue
	a.W, a.H = 80, 30

	cmd := a.handleQueueKey(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("Enter on selected queue item issued no play command")
	}
	if a.activeOvl != overlayNone {
		t.Fatalf("queue overlay remained open: %v", a.activeOvl)
	}
	if got := strings.Join(a.ids, ""); got != "c" {
		t.Fatalf("remaining queue = %q, want c", got)
	}
	if a.cursor != 0 {
		t.Fatalf("cursor = %d, want 0", a.cursor)
	}
}

func TestQueuePlaySelectedMissingTrackLeavesQueue(t *testing.T) {
	a := testApp(library.Track{ID: "a", Title: "a"})
	a.ids = []string{"a", "gone", "c"}
	a.cursor = 1
	a.activeOvl = overlayQueue
	a.W, a.H = 80, 30

	cmd := a.handleQueueKey(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		t.Fatal("missing track issued a play command")
	}
	if got := strings.Join(a.ids, ""); got != "agonec" {
		t.Fatalf("queue changed: %q", got)
	}
	if a.activeOvl != overlayQueue {
		t.Fatalf("overlay closed on missing track: %v", a.activeOvl)
	}
	if a.statusMsg != T("queue_missing_track") {
		t.Fatalf("status = %q, want missing-track hint", a.statusMsg)
	}
}

func TestQueueFooterOffersPlayWhenNonEmpty(t *testing.T) {
	hasPlay := func(hints []keyHint) bool {
		for _, h := range hints {
			if h.action == actionQueuePlaySel {
				return true
			}
		}
		return false
	}
	a := testApp()
	if hasPlay(a.footerHints(scopeOverlayQueue)) {
		t.Fatal("empty queue footer offers play")
	}
	a.ids = []string{"a"}
	if !hasPlay(a.footerHints(scopeOverlayQueue)) {
		t.Fatal("non-empty queue footer missing play hint")
	}
}

func TestQueueFooterChipCountWithinBounds(t *testing.T) {
	for _, n := range []int{0, 1, 2, 5} {
		a := testApp()
		for i := 0; i < n; i++ {
			a.ids = append(a.ids, fmt.Sprintf("q%d", i))
		}
		hints := a.footerHints(scopeOverlayQueue)
		if len(hints) > 4 {
			t.Errorf("queue with %d items footer has %d chips, want <= 4", n, len(hints))
		}
		if len(hints) > 0 && hints[len(hints)-1].action != actionQueueClose {
			t.Errorf("queue with %d items last chip = %s, want close", n, hints[len(hints)-1].action)
		}
	}
}
