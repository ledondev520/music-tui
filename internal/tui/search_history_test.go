package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
)

func newSearchHistoryApp(t *testing.T) *App {
	t.Helper()
	a := testApp(
		library.Track{ID: "t1", Path: "/m/1.mp3", Title: "Blue in Green", Artist: "Miles Davis", Album: "Kind of Blue"},
		library.Track{ID: "t2", Path: "/m/2.mp3", Title: "Blue Moon", Artist: "Bill Evans", Album: "Portrait"},
		library.Track{ID: "t3", Path: "/m/3.mp3", Title: "Autumn Leaves", Artist: "Cannonball", Album: "Somethin' Else"},
	)
	return a
}

// submitSearch opens the search input, types q and presses Enter to commit.
func submitSearch(a *App, q string) {
	a.handleKey(runeMsg("/"))
	a.searchInput.SetValue("")
	for _, ch := range q {
		a.handleKey(runeMsg(string(ch)))
	}
	a.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
}

func TestSearchHistoryPrevNextAndDraft(t *testing.T) {
	a := newSearchHistoryApp(t)
	submitSearch(a, "s:miles")
	submitSearch(a, "a:portrait")
	if len(a.searchHistory) != 2 || a.searchHistory[0] != "a:portrait" || a.searchHistory[1] != "s:miles" {
		t.Fatalf("history = %v", a.searchHistory)
	}
	// Open search fresh, type a draft, then walk backwards and forwards.
	a.handleKey(runeMsg("/"))
	a.searchInput.SetValue("")
	for _, ch := range "draft" {
		a.handleKey(runeMsg(string(ch)))
	}
	a.handleKey(tea.KeyMsg{Type: tea.KeyCtrlP})
	if got := a.searchInput.Value(); got != "a:portrait" {
		t.Fatalf("after first ctrl+p input = %q", got)
	}
	if len(a.filteredIdxs) != 1 || a.filteredTrack(0).ID != "t2" {
		t.Fatalf("first recall filter = %d tracks", len(a.filteredIdxs))
	}
	a.handleKey(tea.KeyMsg{Type: tea.KeyCtrlP})
	if got := a.searchInput.Value(); got != "s:miles" {
		t.Fatalf("after second ctrl+p input = %q", got)
	}
	if len(a.filteredIdxs) != 1 || a.filteredTrack(0).ID != "t1" {
		t.Fatalf("second recall filter = %d tracks", len(a.filteredIdxs))
	}
	// Another Ctrl+P at the oldest entry keeps it.
	a.handleKey(tea.KeyMsg{Type: tea.KeyCtrlP})
	if got := a.searchInput.Value(); got != "s:miles" {
		t.Fatalf("clamped ctrl+p input = %q", got)
	}
	a.handleKey(tea.KeyMsg{Type: tea.KeyCtrlN})
	if got := a.searchInput.Value(); got != "a:portrait" {
		t.Fatalf("after ctrl+n input = %q", got)
	}
	a.handleKey(tea.KeyMsg{Type: tea.KeyCtrlN})
	if got := a.searchInput.Value(); got != "draft" {
		t.Fatalf("after final ctrl+n input = %q, want draft", got)
	}
	// Ctrl+N on the draft is a no-op.
	a.handleKey(tea.KeyMsg{Type: tea.KeyCtrlN})
	if got := a.searchInput.Value(); got != "draft" {
		t.Fatalf("ctrl+n at draft changed input to %q", got)
	}
}

func TestSearchHistoryDedupeCapAndEmpty(t *testing.T) {
	a := newSearchHistoryApp(t)
	// Empty history: keys do nothing.
	a.handleKey(runeMsg("/"))
	a.handleKey(tea.KeyMsg{Type: tea.KeyCtrlP})
	a.handleKey(tea.KeyMsg{Type: tea.KeyCtrlN})
	if a.searchInput.Value() != "" || len(a.searchHistory) != 0 {
		t.Fatalf("empty history changed state: input=%q hist=%v", a.searchInput.Value(), a.searchHistory)
	}
	a.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	submitSearch(a, "x")
	submitSearch(a, "y")
	submitSearch(a, "x")
	if len(a.searchHistory) != 2 || a.searchHistory[0] != "x" || a.searchHistory[1] != "y" {
		t.Fatalf("dedupe history = %v, want [x y]", a.searchHistory)
	}
	// Whitespace-only and trimmed entries.
	a.recordSearchQuery("   ")
	if len(a.searchHistory) != 2 {
		t.Fatalf("blank recorded: %v", a.searchHistory)
	}
	a.recordSearchQuery("  z  ")
	if len(a.searchHistory) != 3 || a.searchHistory[0] != "z" {
		t.Fatalf("trim history = %v", a.searchHistory)
	}
	// Cap at searchHistoryLimit.
	for i := 0; i < searchHistoryLimit+10; i++ {
		a.recordSearchQuery(fmt.Sprintf("q%d", i))
	}
	if len(a.searchHistory) != searchHistoryLimit {
		t.Fatalf("cap = %d, want %d", len(a.searchHistory), searchHistoryLimit)
	}
	if a.searchHistory[0] != fmt.Sprintf("q%d", searchHistoryLimit+9) {
		t.Fatalf("newest = %q", a.searchHistory[0])
	}
	// Reopening resets browsing to the draft.
	a.searchHistIdx = 3
	a.handleKey(runeMsg("/"))
	if a.searchHistIdx != -1 || a.searchHistDraft != "" {
		t.Fatalf("open did not reset history cursor: idx=%d draft=%q", a.searchHistIdx, a.searchHistDraft)
	}
}

func TestSearchHistoryAppliesToOverlayScopesAndKeymap(t *testing.T) {
	a := newQueueSearchApp(t)
	// Record a query; recalling it while the queue overlay search is active
	// re-filters the queue overlay.
	a.recordSearchQuery("s:miles")
	a.activeOvl = overlayQueue
	a.handleKey(runeMsg("/"))
	if a.activeOvl != overlayQueueSearch {
		t.Fatalf("activeOvl = %v, want queue search", a.activeOvl)
	}
	a.handleKey(tea.KeyMsg{Type: tea.KeyCtrlP})
	if a.searchInput.Value() != "s:miles" {
		t.Fatalf("queue recall input = %q", a.searchInput.Value())
	}
	if a.cursor < 0 {
		t.Fatalf("queue cursor = %d", a.cursor)
	}
	// Key resolution: Ctrl+P / Ctrl+N only in the search input scope.
	if got, ok := registry.Resolve([]Scope{scopeTracklist}, runeMsg("ctrl+p"), a); ok && got == actionSearchHistPrev {
		t.Fatalf("ctrl+p outside search input resolved to history prev")
	}
	if got, ok := registry.Resolve([]Scope{scopeInputSearch}, runeMsg("ctrl+p"), a); !ok || got != actionSearchHistPrev {
		t.Fatalf("ctrl+p in search input resolved to %q (ok=%v)", got, ok)
	}
	if got, ok := registry.Resolve([]Scope{scopeInputSearch}, runeMsg("ctrl+n"), a); !ok || got != actionSearchHistNext {
		t.Fatalf("ctrl+n in search input resolved to %q (ok=%v)", got, ok)
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Previous search") || !strings.Contains(table, "Next search") {
		t.Fatal("README key table missing search history actions")
	}
}

func TestSearchHistoryDeleteSelected(t *testing.T) {
	a := newSearchHistoryApp(t)
	submitSearch(a, "s:miles")
	submitSearch(a, "a:portrait")
	submitSearch(a, "t:blue")
	// Not in recall mode: Ctrl+X is a no-op.
	a.handleKey(runeMsg("/"))
	a.handleKey(tea.KeyMsg{Type: tea.KeyCtrlX})
	if len(a.searchHistory) != 3 {
		t.Fatalf("delete without selection changed history: %v", a.searchHistory)
	}
	// Type a draft, recall newest, delete it -> cursor moves to next older.
	a.searchInput.SetValue("draft")
	a.handleKey(tea.KeyMsg{Type: tea.KeyCtrlP})
	if a.searchInput.Value() != "t:blue" {
		t.Fatalf("recall = %q", a.searchInput.Value())
	}
	a.handleKey(tea.KeyMsg{Type: tea.KeyCtrlX})
	if len(a.searchHistory) != 2 || a.searchHistory[0] != "a:portrait" || a.searchHistory[1] != "s:miles" {
		t.Fatalf("history after delete = %v", a.searchHistory)
	}
	if a.searchInput.Value() != "a:portrait" || a.searchHistIdx != 0 {
		t.Fatalf("input=%q idx=%d, want a:portrait idx 0", a.searchInput.Value(), a.searchHistIdx)
	}
	if a.statusMsg != fmt.Sprintf(T("search_history_removed"), "t:blue") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	// Delete remaining two: cursor advances then falls back to draft.
	a.handleKey(tea.KeyMsg{Type: tea.KeyCtrlX})
	if a.searchInput.Value() != "s:miles" || len(a.searchHistory) != 1 {
		t.Fatalf("second delete input=%q hist=%v", a.searchInput.Value(), a.searchHistory)
	}
	a.handleKey(tea.KeyMsg{Type: tea.KeyCtrlX})
	if len(a.searchHistory) != 0 || a.searchInput.Value() != "draft" || a.searchHistIdx != -1 {
		t.Fatalf("final delete input=%q hist=%v idx=%d", a.searchInput.Value(), a.searchHistory, a.searchHistIdx)
	}
	// Empty history: further Ctrl+X is a no-op.
	a.handleKey(tea.KeyMsg{Type: tea.KeyCtrlX})
	if a.searchInput.Value() != "draft" {
		t.Fatalf("noop changed input: %q", a.searchInput.Value())
	}
}

func TestSearchHistoryDeleteKeymap(t *testing.T) {
	a := newSearchHistoryApp(t)
	if got, ok := registry.Resolve([]Scope{scopeInputSearch}, runeMsg("ctrl+x"), a); !ok || got != actionSearchHistDelete {
		t.Fatalf("ctrl+x in search = %q ok=%v", got, ok)
	}
	if got, ok := registry.Resolve([]Scope{scopeTracklist}, runeMsg("ctrl+x"), a); ok && got == actionSearchHistDelete {
		t.Fatal("ctrl+x resolved to history delete outside search")
	}
}
