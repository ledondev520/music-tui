package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestInputSearchTopBottomBindings(t *testing.T) {
	a := newQueueSearchApp(t)
	scopes := []Scope{scopeInputSearch, scopeGlobal}
	ctrlG := tea.KeyMsg{Type: tea.KeyCtrlG}
	ctrlO := tea.KeyMsg{Type: tea.KeyCtrlO}
	if got, ok := registry.Resolve(scopes, ctrlG, a); !ok || got != actionNavTop {
		t.Fatalf("ctrl+g in input.search resolved to %q ok=%v, want nav.top", got, ok)
	}
	if got, ok := registry.Resolve(scopes, ctrlO, a); !ok || got != actionNavBottom {
		t.Fatalf("ctrl+o in input.search resolved to %q ok=%v, want nav.bottom", got, ok)
	}
	if got, ok := registry.Resolve([]Scope{scopeInputAddTracks, scopeGlobal}, ctrlG, a); !ok || got != actionNavTop {
		t.Fatalf("ctrl+g in input.add_tracks resolved to %q ok=%v", got, ok)
	}
	if got, ok := registry.Resolve([]Scope{scopeInputAddTracks, scopeGlobal}, ctrlO, a); !ok || got != actionNavBottom {
		t.Fatalf("ctrl+o in input.add_tracks resolved to %q ok=%v", got, ok)
	}
	matched := false
	// List scopes keep the existing g/G bindings untouched.
	if got, ok := registry.Resolve([]Scope{scopeLocalTracks, scopeGlobal}, ctrlO, a); ok && got == actionNavBottom {
		t.Fatalf("ctrl+o unexpectedly bound in list scope: %v", got)
	}
	// The binding rows exist with the documented labels and scopes.
	for _, bd := range registry.bindings {
		if bd.Action != actionNavTop && bd.Action != actionNavBottom {
			continue
		}
		wantKey := "ctrl+g"
		if bd.Action == actionNavBottom {
			wantKey = "ctrl+o"
		}
		if len(bd.Keys) != 1 || bd.Keys[0] != wantKey {
			continue // the list-scope g/G row for the same action
		}
		hasSearch, hasAdd := false, false
		for _, sc := range bd.Scopes {
			if sc == scopeInputSearch {
				hasSearch = true
			}
			if sc == scopeInputAddTracks {
				hasAdd = true
			}
		}
		if hasSearch && hasAdd {
			matched = true
		}
	}
	if !matched {
		t.Fatal("nav.top/nav.bottom ctrl+g/ctrl+o bindings missing input scopes")
	}
}

func TestInputSearchActionTopBottom(t *testing.T) {
	// Local library search: 2 matches, jump to bottom then top.
	a := newQueueSearchApp(t)
	a.activeTab = tabLocal
	a.activeOvl = overlaySearch
	a.searchInput.SetValue("miles")
	a.applyFilter()
	a.cursorPos = 0
	if n := a.filteredLen(); n < 2 {
		t.Fatalf("filtered len = %d, want >= 2", n)
	}
	_ = a.handleSearchAction(actionNavBottom, tea.KeyMsg{})
	if a.cursorPos != a.filteredLen()-1 {
		t.Fatalf("local bottom = %d, want %d", a.cursorPos, a.filteredLen()-1)
	}
	_ = a.handleSearchAction(actionNavTop, tea.KeyMsg{})
	if a.cursorPos != 0 {
		t.Fatalf("local top = %d, want 0", a.cursorPos)
	}
	// Empty result is a no-op.
	a.searchInput.SetValue("zzz")
	a.applyFilter()
	a.cursorPos = 0
	_ = a.handleSearchAction(actionNavBottom, tea.KeyMsg{})
	if a.cursorPos != 0 {
		t.Fatalf("empty bottom changed cursor to %d", a.cursorPos)
	}

	// Playlist tracks search.
	p := newPlaylistSearchApp()
	p.openPlaylistSearch(t)
	p.typePlaylistQuery("blue")
	p.trackCursor = 0
	_ = p.handlePlaylistSearchAction(actionNavBottom, tea.KeyMsg{})
	if p.trackCursor != p.playlistViewLen()-1 {
		t.Fatalf("playlist bottom = %d, want %d", p.trackCursor, p.playlistViewLen()-1)
	}
	_ = p.handlePlaylistSearchAction(actionNavTop, tea.KeyMsg{})
	if p.trackCursor != 0 {
		t.Fatalf("playlist top = %d, want 0", p.trackCursor)
	}

	// Playlist list search.
	pl := newPlaylistListSearchApp()
	pl.openPlaylistListSearch(t)
	pl.typePlaylistListQuery("night")
	pl.listCursor = 0
	_ = pl.handlePlaylistListSearchAction(actionNavBottom, tea.KeyMsg{})
	if pl.listCursor != pl.playlistListViewLen()-1 {
		t.Fatalf("playlist list bottom = %d, want %d", pl.listCursor, pl.playlistListViewLen()-1)
	}
	_ = pl.handlePlaylistListSearchAction(actionNavTop, tea.KeyMsg{})
	if pl.listCursor != 0 {
		t.Fatalf("playlist list top = %d, want 0", pl.listCursor)
	}
}

func TestOverlaySearchActionTopBottom(t *testing.T) {
	q := newQueueSearchApp(t)
	q.openQueueSearch(t)
	q.typeQueueQuery("blue")
	q.cursor = 0
	_ = q.handleQueueSearchAction(actionNavBottom, tea.KeyMsg{})
	if q.cursor != q.queueViewLen()-1 {
		t.Fatalf("queue bottom = %d, want %d", q.cursor, q.queueViewLen()-1)
	}
	_ = q.handleQueueSearchAction(actionNavTop, tea.KeyMsg{})
	if q.cursor != 0 {
		t.Fatalf("queue top = %d, want 0", q.cursor)
	}
	// Empty filter leaves cursor unchanged even when previously non-zero.
	q.typeQueueQuery("zzz")
	q.cursor = 0
	_ = q.handleQueueSearchAction(actionNavBottom, tea.KeyMsg{})
	if q.cursor != 0 {
		t.Fatalf("queue empty bottom = %d, want 0", q.cursor)
	}

	r, _ := newRecentSearchApp(t)
	r.openRecentSearch(t)
	r.typeRecentQuery("blue")
	r.recentCursor = 0
	_ = r.handleRecentSearchAction(actionNavBottom, tea.KeyMsg{})
	if r.recentCursor != r.recentViewLen()-1 {
		t.Fatalf("recent bottom = %d, want %d", r.recentCursor, r.recentViewLen()-1)
	}
	_ = r.handleRecentSearchAction(actionNavTop, tea.KeyMsg{})
	if r.recentCursor != 0 {
		t.Fatalf("recent top = %d, want 0", r.recentCursor)
	}

	tp, _ := newTopPlayedApp(t)
	openTopPlayed(t, tp)
	tp.activeOvl = overlayTopPlayedSearch
	tp.tpFiltered = []int{0, 1, 2}
	tp.tpCursor = 0
	_ = tp.handleTopPlayedSearchAction(actionNavBottom, tea.KeyMsg{})
	if tp.tpCursor != 2 {
		t.Fatalf("top played bottom = %d, want 2", tp.tpCursor)
	}
	_ = tp.handleTopPlayedSearchAction(actionNavTop, tea.KeyMsg{})
	if tp.tpCursor != 0 {
		t.Fatalf("top played top = %d, want 0", tp.tpCursor)
	}
}

func TestAddTracksActionTopBottom(t *testing.T) {
	a := newPlaylistSearchApp()
	a.addingTracks = true
	a.addResults = []int{0, 1, 2}
	a.addCursor = 1
	_ = a.handleAddTracksAction(actionNavBottom, tea.KeyMsg{})
	if a.addCursor != 2 {
		t.Fatalf("add bottom = %d, want 2", a.addCursor)
	}
	_ = a.handleAddTracksAction(actionNavTop, tea.KeyMsg{})
	if a.addCursor != 0 {
		t.Fatalf("add top = %d, want 0", a.addCursor)
	}
	// Empty results keep the cursor as-is.
	a.addResults = nil
	a.addCursor = 0
	_ = a.handleAddTracksAction(actionNavTop, tea.KeyMsg{})
	if a.addCursor != 0 {
		t.Fatalf("empty add top = %d, want 0", a.addCursor)
	}
}
