package tui

import (
	"testing"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// setQueueSearchQuery puts the queue overlay into search mode with a filter
// applied and no text focus, so navigation actions can be dispatched directly.
func setQueueSearchQuery(t *testing.T, a *App, q string) {
	t.Helper()
	a.searchInput = textinput.New()
	a.searchInput.SetValue(q)
	a.activeOvl = overlayQueueSearch
	a.applyQueueFilter()
	a.cursor = 0
	a.ovlScrollRow = 0
	if a.cursor >= a.queueViewLen() {
		a.cursor = 0
	}
}

func TestQueueSearchActionNavigation(t *testing.T) {
	a := newQueueSearchApp(t)
	setQueueSearchQuery(t, a, "miles")
	// Filtered view: t1 Blue in Green, t2 Blue Moon; t3 hidden.
	if a.queueViewLen() != 2 {
		t.Fatalf("view len = %d, want 2", a.queueViewLen())
	}
	_ = a.handleQueueSearchAction(actionNavDown, tea.KeyMsg{})
	if a.cursor != 1 {
		t.Fatalf("cursor after down = %d, want 1", a.cursor)
	}
	_ = a.handleQueueSearchAction(actionNavDown, tea.KeyMsg{}) // clamp at last row
	if a.cursor != 1 {
		t.Fatalf("cursor clamped = %d, want 1", a.cursor)
	}
	_ = a.handleQueueSearchAction(actionNavUp, tea.KeyMsg{})
	if a.cursor != 0 {
		t.Fatalf("cursor after up = %d, want 0", a.cursor)
	}
	_ = a.handleQueueSearchAction(actionNavUp, tea.KeyMsg{}) // clamp at first row
	if a.cursor != 0 {
		t.Fatalf("cursor clamped at top = %d, want 0", a.cursor)
	}
	_ = a.handleQueueSearchAction(actionNavBottom, tea.KeyMsg{})
	if a.cursor != 1 {
		t.Fatalf("cursor after bottom = %d, want 1", a.cursor)
	}
	_ = a.handleQueueSearchAction(actionNavTop, tea.KeyMsg{})
	if a.cursor != 0 {
		t.Fatalf("cursor after top = %d, want 0", a.cursor)
	}
	// Page down clamps to the last visible row; page up clamps to 0.
	_ = a.handleQueueSearchAction(actionNavPageDown, tea.KeyMsg{})
	if a.cursor != 1 {
		t.Fatalf("cursor after page down = %d, want 1", a.cursor)
	}
	_ = a.handleQueueSearchAction(actionNavPageUp, tea.KeyMsg{})
	if a.cursor != 0 {
		t.Fatalf("cursor after page up = %d, want 0", a.cursor)
	}
	// Filter and queue are untouched by navigation.
	if a.qQuery != "miles" || len(a.ids) != 3 {
		t.Fatalf("state changed: q=%q ids=%v", a.qQuery, a.ids)
	}
}

func TestQueueSearchActionCancelAndPlay(t *testing.T) {
	// Cancel clears the filter and returns to the queue overlay.
	a := newQueueSearchApp(t)
	setQueueSearchQuery(t, a, "blue")
	_ = a.handleQueueSearchAction(actionSearchCancel, tea.KeyMsg{})
	if a.activeOvl != overlayQueue || a.qQuery != "" || a.queueViewLen() != 3 {
		t.Fatalf("after cancel: ovl=%v q=%q len=%d", a.activeOvl, a.qQuery, a.queueViewLen())
	}
	// Search play on the filtered row t3 plays/consumes it.
	b := newQueueSearchApp(t)
	setQueueSearchQuery(t, b, "autumn")
	cmd := b.handleQueueSearchAction(actionSearchPlay, tea.KeyMsg{})
	if cmd == nil {
		t.Fatal("search play returned nil cmd")
	}
	if b.activeOvl != overlayNone || len(b.ids) != 0 {
		t.Fatalf("after play: ovl=%v ids=%v", b.activeOvl, b.ids)
	}
}

func TestRecentSearchActionNavigationAndQueue(t *testing.T) {
	a, st := newRecentSearchApp(t)
	a.openRecentSearch(t)
	a.typeRecentQuery("blue")
	if a.recentViewLen() != 2 {
		t.Fatalf("view len = %d, want 2", a.recentViewLen())
	}
	a.recentCursor = 0
	_ = a.handleRecentSearchAction(actionNavDown, tea.KeyMsg{})
	if a.recentCursor != 1 {
		t.Fatalf("cursor after down = %d, want 1", a.recentCursor)
	}
	_ = a.handleRecentSearchAction(actionNavDown, tea.KeyMsg{})
	if a.recentCursor != 1 {
		t.Fatalf("cursor clamped = %d, want 1", a.recentCursor)
	}
	_ = a.handleRecentSearchAction(actionNavUp, tea.KeyMsg{})
	if a.recentCursor != 0 {
		t.Fatalf("cursor after up = %d, want 0", a.recentCursor)
	}
	_ = a.handleRecentSearchAction(actionNavBottom, tea.KeyMsg{})
	if a.recentCursor != 1 {
		t.Fatalf("cursor after bottom = %d, want 1", a.recentCursor)
	}
	_ = a.handleRecentSearchAction(actionNavTop, tea.KeyMsg{})
	if a.recentCursor != 0 {
		t.Fatalf("cursor after top = %d, want 0", a.recentCursor)
	}
	_ = a.handleRecentSearchAction(actionNavPageDown, tea.KeyMsg{})
	_ = a.handleRecentSearchAction(actionNavPageUp, tea.KeyMsg{})
	if a.recentCursor != 0 {
		t.Fatalf("cursor after page round-trip = %d, want 0", a.recentCursor)
	}
	_ = st
	// Queue append from the filtered row adds the cursor track (t2 Blue Moon,
	// newest first in the "blue" view) to the in-memory queue.
	a.recentCursor = 0
	_ = a.handleRecentSearchAction(actionQueueAppend, tea.KeyMsg{})
	if len(a.ids) != 1 || a.ids[0] != "t2" {
		t.Fatalf("queue after append = %v, want [t2]", a.ids)
	}
	// Queue insert-next on another filtered row prepends it.
	a.recentCursor = 1 // t1 Blue in Green
	_ = a.handleRecentSearchAction(actionQueueInsert, tea.KeyMsg{})
	if len(a.ids) != 2 || a.ids[0] != "t1" || a.ids[1] != "t2" {
		t.Fatalf("queue after insert = %v, want [t1 t2]", a.ids)
	}
	// Cancel clears the filter and returns to the recent overlay.
	_ = a.handleRecentSearchAction(actionSearchCancel, tea.KeyMsg{})
	if a.activeOvl != overlayRecent || a.rQuery != "" || a.recentViewLen() != 3 {
		t.Fatalf("after cancel: ovl=%v q=%q len=%d", a.activeOvl, a.rQuery, a.recentViewLen())
	}
}

func TestTopPlayedSearchActionNavigationAndQueue(t *testing.T) {
	a, st := newTopPlayedApp(t)
	openTopPlayed(t, a)
	a.searchInput = textinput.New()
	a.searchInput.SetValue("blue")
	a.activeOvl = overlayTopPlayedSearch
	a.applyTopPlayedFilter()
	a.tpCursor = 0
	if a.topPlayedViewLen() != 2 {
		t.Fatalf("view len = %d, want 2", a.topPlayedViewLen())
	}
	_ = a.handleTopPlayedSearchAction(actionNavDown, tea.KeyMsg{})
	if a.tpCursor != 1 {
		t.Fatalf("cursor after down = %d, want 1", a.tpCursor)
	}
	_ = a.handleTopPlayedSearchAction(actionNavDown, tea.KeyMsg{})
	if a.tpCursor != 1 {
		t.Fatalf("cursor clamped = %d, want 1", a.tpCursor)
	}
	_ = a.handleTopPlayedSearchAction(actionNavUp, tea.KeyMsg{})
	if a.tpCursor != 0 {
		t.Fatalf("cursor after up = %d, want 0", a.tpCursor)
	}
	_ = a.handleTopPlayedSearchAction(actionNavBottom, tea.KeyMsg{})
	if a.tpCursor != 1 {
		t.Fatalf("cursor after bottom = %d, want 1", a.tpCursor)
	}
	_ = a.handleTopPlayedSearchAction(actionNavTop, tea.KeyMsg{})
	if a.tpCursor != 0 {
		t.Fatalf("cursor after top = %d, want 0", a.tpCursor)
	}
	_ = a.handleTopPlayedSearchAction(actionNavPageDown, tea.KeyMsg{})
	_ = a.handleTopPlayedSearchAction(actionNavPageUp, tea.KeyMsg{})
	if a.tpCursor != 0 {
		t.Fatalf("cursor after page round-trip = %d, want 0", a.tpCursor)
	}
	_ = st
	// Queue append puts the filtered row (t1 Blue in Green, 3 plays) in the queue.
	_ = a.handleTopPlayedSearchAction(actionQueueAppend, tea.KeyMsg{})
	if len(a.ids) != 1 || a.ids[0] != "t1" {
		t.Fatalf("queue after append = %v, want [t1]", a.ids)
	}
	_ = a.handleTopPlayedSearchAction(actionSearchCancel, tea.KeyMsg{})
	if a.activeOvl != overlayTopPlayed || a.tpQuery != "" || a.topPlayedViewLen() != 3 {
		t.Fatalf("after cancel: ovl=%v q=%q len=%d", a.activeOvl, a.tpQuery, a.topPlayedViewLen())
	}
}

func TestPlaylistSearchActionNavigationAndCancel(t *testing.T) {
	a := newPlaylistSearchApp()
	a.openPlaylistSearch(t)
	a.typePlaylistQuery("blue")
	if a.playlistViewLen() != 2 {
		t.Fatalf("view len = %d, want 2", a.playlistViewLen())
	}
	a.trackCursor = 0
	_ = a.handlePlaylistSearchAction(actionNavDown, tea.KeyMsg{})
	if a.trackCursor != 1 {
		t.Fatalf("cursor after down = %d, want 1", a.trackCursor)
	}
	_ = a.handlePlaylistSearchAction(actionNavDown, tea.KeyMsg{})
	if a.trackCursor != 1 {
		t.Fatalf("cursor clamped = %d, want 1", a.trackCursor)
	}
	_ = a.handlePlaylistSearchAction(actionNavUp, tea.KeyMsg{})
	if a.trackCursor != 0 {
		t.Fatalf("cursor after up = %d, want 0", a.trackCursor)
	}
	_ = a.handlePlaylistSearchAction(actionNavPageDown, tea.KeyMsg{})
	if a.trackCursor != 1 {
		t.Fatalf("cursor after page down = %d, want 1", a.trackCursor)
	}
	_ = a.handlePlaylistSearchAction(actionNavPageUp, tea.KeyMsg{})
	if a.trackCursor != 0 {
		t.Fatalf("cursor after page up = %d, want 0", a.trackCursor)
	}
	// Cancel closes the input and clears the playlist filter.
	_ = a.handlePlaylistSearchAction(actionSearchCancel, tea.KeyMsg{})
	if a.activeOvl != overlayNone || a.playlistViewLen() != 3 {
		t.Fatalf("after cancel: ovl=%v len=%d", a.activeOvl, a.playlistViewLen())
	}
}

func TestPlaylistListSearchActionNavigationAndCancel(t *testing.T) {
	a := newPlaylistListSearchApp()
	a.openPlaylistListSearch(t)
	a.typePlaylistListQuery("night")
	if a.playlistListViewLen() != 2 {
		t.Fatalf("view len = %d, want 2", a.playlistListViewLen())
	}
	a.listCursor = 0
	_ = a.handlePlaylistListSearchAction(actionNavDown, tea.KeyMsg{})
	if a.listCursor != 1 {
		t.Fatalf("cursor after down = %d, want 1", a.listCursor)
	}
	_ = a.handlePlaylistListSearchAction(actionNavDown, tea.KeyMsg{})
	if a.listCursor != 1 {
		t.Fatalf("cursor clamped = %d, want 1", a.listCursor)
	}
	_ = a.handlePlaylistListSearchAction(actionNavUp, tea.KeyMsg{})
	if a.listCursor != 0 {
		t.Fatalf("cursor after up = %d, want 0", a.listCursor)
	}
	_ = a.handlePlaylistListSearchAction(actionNavPageDown, tea.KeyMsg{})
	if a.listCursor != 1 {
		t.Fatalf("cursor after page down = %d, want 1", a.listCursor)
	}
	_ = a.handlePlaylistListSearchAction(actionNavPageUp, tea.KeyMsg{})
	if a.listCursor != 0 {
		t.Fatalf("cursor after page up = %d, want 0", a.listCursor)
	}
	_ = a.handlePlaylistListSearchAction(actionSearchCancel, tea.KeyMsg{})
	if a.activeOvl != overlayNone || a.playlistListViewLen() != 4 {
		t.Fatalf("after cancel: ovl=%v len=%d", a.activeOvl, a.playlistListViewLen())
	}
}
