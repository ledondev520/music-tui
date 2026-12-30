package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func newPlaylistSearchApp() *App {
	all := []library.Track{
		{ID: "1", Path: "/m/1.mp3", Title: "Blue in Green", Artist: "Miles", Album: "Kind of Blue"},
		{ID: "2", Path: "/m/2.mp3", Title: "Blue Moon", Artist: "Miles", Album: "Kind of Blue"},
		{ID: "3", Path: "/m/3.mp3", Title: "Autumn Leaves", Artist: "Cannonball", Album: "Somethin' Else"},
	}
	a := testApp(all...)
	a.W, a.H = 100, 30
	a.mqPlRow = NewMarquee("", marqueeSep)
	a.mqRow = NewMarquee("", marqueeSep)
	a.searchInput = textinput.New()
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	a.playlists = []store.Playlist{{ID: "p1", Name: "Mix"}}
	a.plTracks = append([]library.Track(nil), all...)
	a.trackCursor = 0
	return a
}

func (a *App) openPlaylistSearch(t *testing.T) {
	t.Helper()
	if cmd := a.handlePlaylistTracksKey(runeMsg("/")); cmd == nil {
		t.Fatal("slash in playlist tracks did not focus search input")
	}
	if a.activeOvl != overlaySearch {
		t.Fatalf("activeOvl = %v, want overlaySearch", a.activeOvl)
	}
}

func (a *App) typePlaylistQuery(q string) {
	a.searchInput.SetValue(q)
	a.applyPlaylistFilter()
}

func TestPlaylistSearchFiltersOnlyPlaylist(t *testing.T) {
	a := newPlaylistSearchApp()
	if a.filteredLen() != 3 {
		t.Fatalf("local filtered len = %d, want 3", a.filteredLen())
	}
	a.openPlaylistSearch(t)
	// Typing goes through the shared input handler, not the local filter.
	a.handleSearchKey(runeMsg("b"))
	a.handleSearchKey(runeMsg("l"))
	a.handleSearchKey(runeMsg("u"))
	a.handleSearchKey(runeMsg("e"))
	if a.searchInput.Value() != "blue" {
		t.Fatalf("search value = %q, want blue", a.searchInput.Value())
	}
	if a.playlistViewLen() != 2 {
		t.Fatalf("playlist filtered len = %d, want 2", a.playlistViewLen())
	}
	if a.filteredLen() != 3 {
		t.Fatalf("local filtered len = %d, want unaffected 3", a.filteredLen())
	}
	if a.trackCursor != 0 {
		t.Fatalf("cursor = %d, want 0", a.trackCursor)
	}
	if got := a.playlistTrackAt(0); got.ID != "1" {
		t.Fatalf("first result = %q, want 1", got.ID)
	}
	if got := a.playlistPlayingPos("2"); got != 1 {
		t.Fatalf("playing pos of 2 = %d, want 1", got)
	}
	if got := a.playlistPlayingPos("3"); got != -1 {
		t.Fatalf("playing pos of hidden track = %d, want -1", got)
	}
}

func TestPlaylistSearchPrefixSemantics(t *testing.T) {
	a := newPlaylistSearchApp()
	a.openPlaylistSearch(t)
	a.typePlaylistQuery("s:miles")
	if a.playlistViewLen() != 2 {
		t.Fatalf("artist prefix len = %d, want 2", a.playlistViewLen())
	}
	a.typePlaylistQuery("t:autumn")
	if a.playlistViewLen() != 1 || a.playlistTrackAt(0).ID != "3" {
		t.Fatalf("title prefix view len=%d first=%q", a.playlistViewLen(), a.playlistTrackAt(0).ID)
	}
	a.typePlaylistQuery("a:nothing")
	if a.playlistViewLen() != 0 {
		t.Fatalf("no-match len = %d, want 0", a.playlistViewLen())
	}
}

func TestPlaylistSearchPlayKeepsFilter(t *testing.T) {
	a := newPlaylistSearchApp()
	a.st = openActionTestStore(t)
	pl, err := a.st.CreatePlaylist("Mix")
	if err != nil {
		t.Fatal(err)
	}
	for i, tr := range a.plTracks {
		if err := a.st.UpsertTrack(tr, 1); err != nil {
			t.Fatal(err)
		}
		if err := a.st.AddTrackToPlaylist(pl.ID, tr.ID, i); err != nil {
			t.Fatal(err)
		}
	}
	a.playlists = []store.Playlist{pl}
	a.openPlaylistSearch(t)
	a.typePlaylistQuery("blue")
	a.handlePlaylistTracksKey(runeMsg("j")) // nav in playlist scope
	if a.trackCursor != 1 {
		t.Fatalf("cursor after j = %d, want 1", a.trackCursor)
	}
	cmd := a.handleSearchKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.activeOvl != overlayNone {
		t.Fatalf("enter did not close search: %v", a.activeOvl)
	}
	if a.searchInput.Value() != "blue" || a.plSearchQuery != "blue" {
		t.Fatalf("query after enter = %q / %q", a.searchInput.Value(), a.plSearchQuery)
	}
	if cmd == nil {
		t.Fatal("enter did not return a play command")
	}
	msg, ok := cmd().(playlistPlayMsg)
	if !ok {
		t.Fatalf("play message = %T, want playlistPlayMsg", cmd())
	}
	// "blue" matches real positions 0 and 1; cursor 1 is real position 1.
	if msg.startPos != 1 {
		t.Fatalf("startPos = %d, want 1", msg.startPos)
	}
	if a.playlistViewLen() != 2 {
		t.Fatalf("filtered len after play = %d, want 2", a.playlistViewLen())
	}
}

func TestPlaylistSearchClearRestoresAndAnchorsPlaying(t *testing.T) {
	a := newPlaylistSearchApp()
	a.currentTrack = &a.tracks[2]
	a.openPlaylistSearch(t)
	a.typePlaylistQuery("blue")
	a.handleSearchKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayNone {
		t.Fatalf("esc left overlay %v", a.activeOvl)
	}
	if a.searchInput.Value() != "" || a.plSearchQuery != "" || a.plFiltered != nil {
		t.Fatalf("esc did not clear playlist search: val=%q q=%q f=%v", a.searchInput.Value(), a.plSearchQuery, a.plFiltered)
	}
	if a.playlistViewLen() != 3 {
		t.Fatalf("view len after clear = %d, want 3", a.playlistViewLen())
	}
	if a.trackCursor != 2 {
		t.Fatalf("cursor after clear = %d, want anchored to playing row 2", a.trackCursor)
	}
	if a.depth != playlistDepthTracks {
		t.Fatalf("esc inside search left the track level: depth=%v", a.depth)
	}
}

func TestPlaylistSearchClearFilterKeyOutsideInput(t *testing.T) {
	a := newPlaylistSearchApp()
	a.currentTrack = &a.tracks[1]
	a.openPlaylistSearch(t)
	a.typePlaylistQuery("blue")
	a.activeOvl = overlayNone
	a.searchInput.Blur()
	// First Esc resolves to clear_filter, not playlist.back.
	a.handlePlaylistTracksKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.depth != playlistDepthTracks {
		t.Fatalf("esc with active filter left the track level: depth=%v", a.depth)
	}
	if a.plSearchQuery != "" || a.playlistViewLen() != 3 {
		t.Fatalf("filter not cleared: q=%q len=%d", a.plSearchQuery, a.playlistViewLen())
	}
	if a.trackCursor != 1 {
		t.Fatalf("cursor = %d, want anchored to playing row 1", a.trackCursor)
	}
	// Second Esc now returns to the playlist list level.
	a.handlePlaylistTracksKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.depth != playlistDepthList {
		t.Fatalf("second esc did not leave track level: depth=%v", a.depth)
	}
}

func TestPlaylistSearchEmptyStateShowsQuery(t *testing.T) {
	a := newPlaylistSearchApp()
	a.openPlaylistSearch(t)
	old := ActiveLang()
	SetLang(LangEN)
	defer SetLang(old)
	a.typePlaylistQuery("zzzz")
	a.activeOvl = overlayNone
	out := auditANSI.ReplaceAllString(a.renderSharedTrackList(a.playlistTrackCtx(), 60, 10), "")
	if !strings.Contains(out, "zzzz") {
		t.Fatalf("empty playlist search state does not show query:\n%s", out)
	}
	if !strings.Contains(out, "❮Esc❯") {
		t.Fatalf("empty playlist search state missing clear chip:\n%s", out)
	}
}

func TestPlaylistFilterChipVisibleWithoutInput(t *testing.T) {
	a := newPlaylistSearchApp()
	old := ActiveLang()
	SetLang(LangEN)
	defer SetLang(old)
	a.openPlaylistSearch(t)
	a.typePlaylistQuery("blue")
	a.activeOvl = overlayNone
	out := auditANSI.ReplaceAllString(a.renderSharedTrackList(a.playlistTrackCtx(), 70, 10), "")
	if !strings.Contains(out, "blue") || !strings.Contains(out, "❮Esc❯") {
		t.Fatalf("header filter chip missing query or clear hint:\n%s", out)
	}
	if strings.Contains(out, "Autumn Leaves") {
		t.Fatalf("filtered playlist view still shows non-matching track:\n%s", out)
	}
}

func TestPlaylistSearchRefreshesOnTrackLoad(t *testing.T) {
	a := newPlaylistSearchApp()
	a.openPlaylistSearch(t)
	a.typePlaylistQuery("blue")
	a.activeOvl = overlayNone
	// Reload drops every matching track and adds a new matching one.
	_, _ = a.Update(playlistTracksLoadedMsg{
		playlistID: "p1",
		tracks: []library.Track{
			{ID: "3", Title: "Autumn Leaves", Artist: "Cannonball", Album: "Somethin' Else"},
			{ID: "4", Title: "Blue Trane", Artist: "Coltrane", Album: "Blue Trane"},
		},
		count: 2,
	})
	if a.playlistViewLen() != 1 {
		t.Fatalf("filtered len after reload = %d, want 1", a.playlistViewLen())
	}
	if got := a.playlistTrackAt(0); got.ID != "4" {
		t.Fatalf("filtered track after reload = %q, want 4", got.ID)
	}
	if a.trackCursor != 0 {
		t.Fatalf("cursor after reload = %d, want 0", a.trackCursor)
	}
}

func TestPlaylistSearchClearedOnLeavingLevelAndTab(t *testing.T) {
	a := newPlaylistSearchApp()
	a.openPlaylistSearch(t)
	a.typePlaylistQuery("blue")
	a.handlePlaylistTracksKey(tea.KeyMsg{Type: tea.KeyEsc}) // clears filter
	if a.plSearchQuery != "" {
		t.Fatalf("first esc did not clear search: %q", a.plSearchQuery)
	}
	a.handlePlaylistTracksKey(tea.KeyMsg{Type: tea.KeyEsc}) // back to list
	if a.depth != playlistDepthList {
		t.Fatalf("depth = %v, want list", a.depth)
	}

	// Tab switch clears a playlist filter on the track level too.
	a.depth = playlistDepthTracks
	a.openPlaylistSearch(t)
	a.typePlaylistQuery("blue")
	a.searchInput.SetValue("blue")
	a.switchTab()
	if a.activeTab != tabLocal {
		t.Fatalf("activeTab = %v, want local", a.activeTab)
	}
	if a.plSearchQuery != "" || a.plFiltered != nil || a.searchInput.Value() != "" {
		t.Fatalf("tab switch left playlist search state: q=%q val=%q", a.plSearchQuery, a.searchInput.Value())
	}
	if a.depth = playlistDepthTracks; a.playlistViewLen() != 3 {
		t.Fatalf("playlist view len after tab switch = %d, want 3", a.playlistViewLen())
	}
}

func TestPlaylistSearchPreservesLocalQueryAcrossTabs(t *testing.T) {
	a := newPlaylistSearchApp()
	a.activeTab = tabLocal
	a.searchInput.SetValue("autumn")
	a.applyFilter()
	if a.filteredLen() != 1 {
		t.Fatalf("local filtered len = %d, want 1", a.filteredLen())
	}
	a.switchTab()
	if a.activeTab != tabPlaylist {
		t.Fatalf("activeTab = %v, want playlist", a.activeTab)
	}
	if a.searchInput.Value() != "" {
		t.Fatalf("playlist tab inherited local query %q", a.searchInput.Value())
	}
	a.openPlaylistSearch(t)
	a.typePlaylistQuery("blue")
	if a.filteredLen() != 1 {
		t.Fatalf("local filter disturbed by playlist search: len=%d", a.filteredLen())
	}
	a.searchInput.SetValue("blue")
	a.switchTab()
	if a.activeTab != tabLocal {
		t.Fatalf("activeTab = %v, want local", a.activeTab)
	}
	if a.searchInput.Value() != "autumn" {
		t.Fatalf("local query after return = %q, want restored", a.searchInput.Value())
	}
	if a.filteredLen() != 1 {
		t.Fatalf("local filtered len after return = %d, want 1", a.filteredLen())
	}
}

func TestPlaylistSearchRemoveAndLikeUseRealTrack(t *testing.T) {
	a := newPlaylistSearchApp()
	a.st = openActionTestStore(t)
	a.openPlaylistSearch(t)
	a.typePlaylistQuery("blue")
	a.activeOvl = overlayNone
	a.searchInput.Blur()
	// Filtered row 1 is real row 1 ("Blue Moon"); remove it and verify undo
	// position is the real playlist index.
	a.trackCursor = 1
	cmd := a.handlePlaylistTracksKey(runeMsg("x"))
	if cmd == nil {
		t.Fatal("remove did not issue a command")
	}
	if a.undoRemove == nil || a.undoRemove.trackID != "2" || a.undoRemove.position != 1 {
		t.Fatalf("undoRemove = %+v, want track 2 at real position 1", a.undoRemove)
	}
	// Like target follows the filtered cursor.
	if tgt := a.likeTarget(); tgt == nil || tgt.ID != "2" {
		t.Fatalf("likeTarget = %+v, want track 2", tgt)
	}
}

func TestPlaylistSearchMoveOperatesSelectedTrack(t *testing.T) {
	a := newPlaylistSearchApp()
	a.st = openActionTestStore(t)
	a.openPlaylistSearch(t)
	a.typePlaylistQuery("blue")
	a.activeOvl = overlayNone
	a.searchInput.Blur()
	a.trackCursor = 0
	cmd := a.handlePlaylistTracksKey(runeMsg("J"))
	if cmd == nil {
		t.Fatal("move did not issue a command")
	}
	msg, ok := cmd().(playlistTracksLoadedMsg)
	if !ok || msg.err != nil {
		t.Fatalf("move command message = %T %+v", cmd(), cmd())
	}
}

func TestPlaylistSearchKeyBindingAndHelp(t *testing.T) {
	a := newPlaylistSearchApp()
	got, ok := registry.Resolve([]Scope{scopePlaylistTracks, scopeTracklist, scopeGlobal}, runeMsg("/"), a)
	if !ok || got != actionSearch {
		t.Fatalf("/ in playlist tracks resolved to %q", got)
	}
	help := auditANSI.ReplaceAllString(a.renderHelpOverlay(), "")
	if !strings.Contains(help, "搜索") && !strings.Contains(help, "Search") {
		t.Fatalf("help overlay missing search binding:\n%s", help)
	}
	// Esc resolves to playlist.back with no filter and clear_filter while one
	// is visible.
	a.plSearchQuery = ""
	if got, ok := registry.Resolve([]Scope{scopePlaylistTracks, scopeTracklist, scopeGlobal}, tea.KeyMsg{Type: tea.KeyEsc}, a); !ok || got != actionPlaylistBack {
		t.Fatalf("esc without filter resolved to %q", got)
	}
	a.plSearchQuery = "blue"
	if got, ok := registry.Resolve([]Scope{scopePlaylistTracks, scopeTracklist, scopeGlobal}, tea.KeyMsg{Type: tea.KeyEsc}, a); !ok || got != actionClearFilter {
		t.Fatalf("esc with filter resolved to %q", got)
	}
}
