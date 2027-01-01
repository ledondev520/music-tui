package tui

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/lyrics"
	"github.com/lonsty/music-tui/internal/store"
)

func groupTestApp() *App {
	a := testApp(
		library.Track{ID: "a1", Title: "One", Artist: "A", Album: "Alpha"},
		library.Track{ID: "a2", Title: "Two", Artist: "A", Album: "Alpha"},
		library.Track{ID: "b1", Title: "Three", Artist: "B", Album: "Beta"},
	)
	a.activeTab = tabLocal
	a.view = libraryViewAlbums
	a.rebuildGroups()
	return a
}

func TestGroupKeyNavigationAndDrilldown(t *testing.T) {
	a := groupTestApp()
	a.handleGroupKey(runeMsg("j"))
	if a.groupCursor != 1 {
		t.Fatalf("groupCursor after j = %d, want 1", a.groupCursor)
	}
	a.handleGroupKey(runeMsg("j"))
	if a.groupCursor != 1 {
		t.Fatalf("groupCursor = %d, want clamped at 1", a.groupCursor)
	}
	a.handleGroupKey(runeMsg("k"))
	if a.groupCursor != 0 {
		t.Fatalf("groupCursor after k = %d, want 0", a.groupCursor)
	}
	a.handleGroupKey(runeMsg("G"))
	if a.groupCursor != 1 {
		t.Fatalf("groupCursor after G = %d, want 1", a.groupCursor)
	}
	a.handleGroupKey(runeMsg("g"))
	if a.groupCursor != 0 {
		t.Fatalf("groupCursor after g = %d, want 0", a.groupCursor)
	}

	// Enter drills into the selected album.
	a.handleGroupKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.drilldown == nil || a.view != libraryViewTracks {
		t.Fatalf("drilldown=%v view=%v, want drilldown to tracks", a.drilldown, a.view)
	}
	if a.filteredLen() != 2 {
		t.Fatalf("filtered len = %d, want 2 tracks in Alpha", a.filteredLen())
	}
	// Esc returns to the album view.
	a.view = libraryViewAlbums
	a.handleGroupKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.drilldown != nil {
		t.Fatal("Esc did not clear drilldown")
	}
}

func TestGroupKeyLikeAndSearchClear(t *testing.T) {
	a := groupTestApp()
	a.st = openActionTestStore(t)
	a.groupCursor = 1 // Beta -> b1
	cmd := a.handleGroupKey(runeMsg("L"))
	if cmd == nil {
		t.Fatal("L in group view did not issue favorite command")
	}
	if msg, ok := cmd().(favoritesGroupChangedMsg); !ok || len(msg.ids) == 0 {
		t.Fatalf("favorite command message = %T %+v, want group toggle", cmd(), cmd())
	}

	// Esc with an active search query clears it.
	a.searchInput.SetValue("beta")
	a.lastQuery = "beta"
	a.applyFilter()
	a.handleGroupKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.searchInput.Value() != "" {
		t.Fatalf("Esc did not clear search query: %q", a.searchInput.Value())
	}
}

func TestHelpAndInfoOverlayKeys(t *testing.T) {
	a := testApp()
	a.activeOvl = overlayHelp
	a.handleHelpKey(runeMsg("j"))
	if a.ovlScrollRow != 1 {
		t.Fatalf("help ovlScrollRow = %d, want 1", a.ovlScrollRow)
	}
	a.handleHelpKey(runeMsg("k"))
	a.handleHelpKey(runeMsg("k"))
	if a.ovlScrollRow != 0 {
		t.Fatalf("help ovlScrollRow = %d, want 0 after scroll up past top", a.ovlScrollRow)
	}
	a.handleHelpKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayNone {
		t.Fatalf("activeOvl = %v, want none after Esc", a.activeOvl)
	}

	b := testApp()
	b.activeOvl = overlayInfo
	b.handleInfoKey(runeMsg("j"))
	if b.ovlScrollRow != 1 {
		t.Fatalf("info ovlScrollRow = %d, want 1", b.ovlScrollRow)
	}
	b.handleInfoKey(tea.KeyMsg{Type: tea.KeyEsc})
	if b.activeOvl != overlayNone {
		t.Fatalf("activeOvl = %v, want none after Esc", b.activeOvl)
	}
}

func TestHelpAndInfoOverlayPageScroll(t *testing.T) {
	a := testApp()
	a.W, a.H = 100, 20
	page := a.overlayBodyAvailFor(3)
	if page < 2 {
		t.Fatalf("overlayBodyAvailFor(3) = %d, want >= 2", page)
	}
	if page >= a.overlayBodyAvail() {
		t.Fatalf("help page %d must be smaller than the 2-hint page %d", page, a.overlayBodyAvail())
	}
	a.activeOvl = overlayHelp
	a.handleHelpKey(tea.KeyMsg{Type: tea.KeyPgDown})
	if a.ovlScrollRow != page {
		t.Fatalf("help ovlScrollRow after PgDn = %d, want %d", a.ovlScrollRow, page)
	}
	a.handleHelpKey(tea.KeyMsg{Type: tea.KeyCtrlD})
	if a.ovlScrollRow != 2*page {
		t.Fatalf("help ovlScrollRow after Ctrl+D = %d, want %d", a.ovlScrollRow, 2*page)
	}
	a.handleHelpKey(tea.KeyMsg{Type: tea.KeyPgUp})
	if a.ovlScrollRow != page {
		t.Fatalf("help ovlScrollRow after PgUp = %d, want %d", a.ovlScrollRow, page)
	}
	a.handleHelpKey(tea.KeyMsg{Type: tea.KeyCtrlU})
	a.handleHelpKey(tea.KeyMsg{Type: tea.KeyPgUp})
	if a.ovlScrollRow != 0 {
		t.Fatalf("help ovlScrollRow after PgUps = %d, want 0", a.ovlScrollRow)
	}

	b := testApp()
	b.W, b.H = 100, 20
	b.activeOvl = overlayInfo
	b.handleInfoKey(tea.KeyMsg{Type: tea.KeyPgDown})
	if b.ovlScrollRow != page {
		t.Fatalf("info ovlScrollRow after PgDn = %d, want %d", b.ovlScrollRow, page)
	}
	b.handleInfoKey(tea.KeyMsg{Type: tea.KeyPgUp})
	if b.ovlScrollRow != 0 {
		t.Fatalf("info ovlScrollRow after PgUp = %d, want 0", b.ovlScrollRow)
	}
}

func TestOpenAndCloseSettings(t *testing.T) {
	a := testApp()
	a.musicDir = "/music"
	a.chip8Options = "--sf2 nes"
	a.musicDirInput = textinput.New()
	a.settingsInput = textinput.New()

	a.openSettings()
	if a.activeOvl != overlaySettings || a.settingsEditing {
		t.Fatalf("openSettings: ovl=%v editing=%v", a.activeOvl, a.settingsEditing)
	}
	if a.musicDirInput.Value() != "/music" || a.settingsInput.Value() != "--sf2 nes" {
		t.Fatalf("inputs = %q / %q", a.musicDirInput.Value(), a.settingsInput.Value())
	}
	a.closeSettings()
	if a.activeOvl != overlayNone || a.settingsEditing {
		t.Fatalf("closeSettings: ovl=%v editing=%v", a.activeOvl, a.settingsEditing)
	}
}

func TestSetLibraryViewAndSwitchTab(t *testing.T) {
	a := groupTestApp()
	a.activeTab = tabLocal
	a.setLibraryView(libraryViewArtists)
	if a.view != libraryViewArtists {
		t.Fatalf("view = %v, want artists", a.view)
	}
	a.setLibraryView(libraryViewTracks)
	if a.view != libraryViewTracks {
		t.Fatalf("view = %v, want tracks", a.view)
	}

	// Switching from Local to Playlist with empty playlists loads them.
	a.activeTab = tabLocal
	a.playlists = nil
	cmd := a.switchTab()
	if cmd == nil {
		t.Fatal("switchTab to empty playlist tab did not return a load command")
	}
	if _, ok := cmd().(playlistsLoadedMsg); !ok {
		t.Fatalf("switchTab command message = %T, want playlistsLoadedMsg", cmd())
	}
	if a.activeTab != tabPlaylist {
		t.Fatalf("activeTab = %v, want playlist", a.activeTab)
	}

	// Switching back to Local restores the filter and cursor.
	a.searchInput.SetValue("")
	a.applyFilter()
	a.currentTrack = &a.tracks[0]
	a.cursorPos = 2
	a.switchTab()
	if a.activeTab != tabLocal {
		t.Fatalf("activeTab = %v, want local", a.activeTab)
	}
	if a.cursorPos != 0 {
		t.Fatalf("cursorPos = %d, want anchored to playing track 0", a.cursorPos)
	}
}

func TestPlaylistListActions(t *testing.T) {
	a := testApp()
	a.mqPlRow = NewMarquee("", marqueeSep)
	a.nameInput = textinput.New()
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.playlists = []store.Playlist{
		{ID: store.FavoritesPlaylistID, Name: "Favorites"},
		{ID: "p2", Name: "Late Night"},
	}
	a.listCursor = 0

	a.handlePlaylistListAction(actionNavDown, tea.KeyMsg{})
	if a.listCursor != 1 {
		t.Fatalf("listCursor = %d, want 1", a.listCursor)
	}
	a.handlePlaylistListAction(actionNavUp, tea.KeyMsg{})
	if a.listCursor != 0 {
		t.Fatalf("listCursor = %d, want 0", a.listCursor)
	}

	// Enter opens the playlist and returns a load command.
	cmd := a.handlePlaylistListAction(actionOpenPlaylist, tea.KeyMsg{})
	if cmd == nil || a.depth != playlistDepthTracks {
		t.Fatalf("open playlist: cmd=%v depth=%v", cmd, a.depth)
	}

	// New playlist enters inline input mode.
	a.depth = playlistDepthList
	cmd = a.handlePlaylistListAction(actionPlaylistNew, tea.KeyMsg{})
	if a.inputMode != playlistInputCreate || cmd == nil {
		t.Fatalf("new playlist: inputMode=%v cmd=%v", a.inputMode, cmd)
	}

	// Rename/delete are refused for the built-in Favorites playlist.
	a.listCursor = 0
	a.inputMode = playlistInputNone
	a.handlePlaylistListAction(actionPlaylistRename, tea.KeyMsg{})
	if a.inputMode != playlistInputNone {
		t.Fatal("rename allowed on Favorites playlist")
	}
	a.handlePlaylistListAction(actionPlaylistDelete, tea.KeyMsg{})
	if a.activeOvl != overlayNone {
		t.Fatal("delete confirm opened for Favorites playlist")
	}

	// Rename/delete work for a user playlist.
	a.listCursor = 1
	a.handlePlaylistListAction(actionPlaylistRename, tea.KeyMsg{})
	if a.inputMode != playlistInputRename || a.nameInput.Value() != "Late Night" {
		t.Fatalf("rename: mode=%v value=%q", a.inputMode, a.nameInput.Value())
	}
	a.inputMode = playlistInputNone
	a.handlePlaylistListAction(actionPlaylistDelete, tea.KeyMsg{})
	if a.activeOvl != overlayDeletePlaylist {
		t.Fatalf("activeOvl = %v, want delete confirm", a.activeOvl)
	}
}

func TestPlaylistMarqueeWidthMatchesCountColumn(t *testing.T) {
	a := testApp()
	a.mqPlRow = NewMarquee("", marqueeSep)
	a.mqRow = NewMarquee("", marqueeSep)
	a.mqTitle = NewMarquee("", marqueeSep)
	a.mqMeta = NewMarquee("", marqueeSep)
	a.mqArtist = NewMarquee("", marqueeSep)
	a.mqAlbum = NewMarquee("", marqueeSep)
	a.W, a.H = 100, 30
	a.playlists = []store.Playlist{{ID: "p1", Name: "Long", TrackCount: 123456789}}
	a.refreshPlListMaxColW()
	if a.plListMaxColW <= 8 {
		t.Fatalf("plListMaxColW = %d, want > 8 for 123456789 tracks", a.plListMaxColW)
	}
	// Middle column width used by renderPlaylistListLevel.
	listW := a.trackListInnerW()
	want := listW - 2 - a.plListMaxColW
	if want < 4 {
		want = 4
	}
	// Name slightly wider than want (but narrower than the old hardcoded
	// 8-column width would allow): it must scroll under the cached width.
	name := strings.Repeat("x", want+1)
	a.playlists[0].Name = name
	a.syncPlaylistRowMarquee()
	for i := 0; i < marqueePauseTicks+2; i++ {
		a.tickMarquees()
	}
	if a.mqPlRow.offset == 0 {
		t.Fatalf("marquee did not scroll for name width %d (want middle column %d)", a.mqPlRow.textW, want)
	}
	if got := strWidth(a.mqPlRow.Render(want)); got != want {
		t.Fatalf("rendered marquee width = %d, want %d", got, want)
	}
}

func TestRenderCacheHelpers(t *testing.T) {
	a := testApp(
		library.Track{ID: "1", Title: "one"},
		library.Track{ID: "2", Title: "two"},
	)
	a.W, a.H = 100, 30
	a.mqTitle = NewMarquee("a very long title that scrolls", marqueeSep)
	a.mqMeta = NewMarquee("artist", marqueeSep)
	a.mqArtist = NewMarquee("artist", marqueeSep)
	a.mqAlbum = NewMarquee("album", marqueeSep)
	a.mqRow = NewMarquee("row", marqueeSep)
	a.mqPlRow = NewMarquee("pl", marqueeSep)
	a.playlists = []store.Playlist{
		{ID: "p1", Name: "One", TrackCount: 12},
		{ID: "p2", Name: "Two", TrackCount: 1234},
	}
	a.playlistTrackCtx()
	a.refreshPlListMaxColW()
	if a.plListMaxColW <= 4 {
		t.Fatalf("plListMaxColW = %d, want > 4 for 1234 tracks", a.plListMaxColW)
	}
	a.tickMarquees()

	// maybeRestorePlaylistTracks triggers a load for a known playlist once.
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	a.restorePlaylistID = "p1"
	a.st = nil
	cmd := a.maybeRestorePlaylistTracks()
	if cmd == nil {
		t.Fatal("maybeRestorePlaylistTracks did not return a command for p1")
	}
	if a.restorePlaylistID != "" {
		t.Fatal("restorePlaylistID not cleared")
	}
	if cmd2 := a.maybeRestorePlaylistTracks(); cmd2 != nil {
		t.Fatal("second maybeRestorePlaylistTracks returned a command")
	}

	// anchorPlaylistTrackCursor anchors to the playing track.
	a.plTracks = []library.Track{{ID: "x"}, {ID: "2"}}
	a.trackCursor = 0
	a.currentTrack = &a.plTracks[1]
	a.anchorPlaylistTrackCursor()
	if a.trackCursor != 1 {
		t.Fatalf("trackCursor = %d, want 1", a.trackCursor)
	}
}

func TestRenderBrowseCursorLine(t *testing.T) {
	out := renderBrowseCursorLine("Hello world", 60, 11)
	plain := auditANSI.ReplaceAllString(out, "")
	if !strings.Contains(plain, "Hello world") {
		t.Errorf("browse line missing text: %q", plain)
	}
	if !strings.Contains(plain, "─") {
		t.Errorf("browse line missing rules: %q", plain)
	}
	if w := strWidth(plain); w != 60 {
		t.Errorf("browse line width = %d, want 60", w)
	}
	// Narrow width falls back to plain centered text.
	narrow := auditANSI.ReplaceAllString(renderBrowseCursorLine("Hello", 10, 5), "")
	if !strings.Contains(narrow, "Hello") {
		t.Errorf("narrow browse line missing text: %q", narrow)
	}
}

func TestRenderBrowseCursorLineHonorsIconSet(t *testing.T) {
	oldIcons := ActiveIconSet()
	t.Cleanup(func() { setIconSet(oldIcons) })

	cases := []struct {
		set  iconSet
		icon string
	}{
		{iconSetNerdFont, "\uf144"},
		{iconSetEmoji, "▶"},
		{iconSetPlain, ">"},
	}
	for _, tc := range cases {
		setIconSet(tc.set)
		out := auditANSI.ReplaceAllString(renderBrowseCursorLine("Hello world", 60, 11), "")
		if !strings.Contains(out, tc.icon) {
			t.Errorf("icon set %v: browse line missing %q: %q", tc.set, tc.icon, out)
		}
		if w := strWidth(out); w != 60 {
			t.Errorf("icon set %v: browse line width = %d, want 60", tc.set, w)
		}
	}
}

func TestIconCheckHonorsIconSet(t *testing.T) {
	oldIcons := ActiveIconSet()
	t.Cleanup(func() { setIconSet(oldIcons) })

	setIconSet(iconSetNerdFont)
	if got := iconCheck(); got != "✓" {
		t.Errorf("nerd iconCheck = %q, want ✓", got)
	}
	setIconSet(iconSetEmoji)
	if got := iconCheck(); got != "✓" {
		t.Errorf("emoji iconCheck = %q, want ✓", got)
	}
	setIconSet(iconSetPlain)
	if got := iconCheck(); got != "+" {
		t.Errorf("plain iconCheck = %q, want +", got)
	}
}

func TestRetroLabel(t *testing.T) {
	if got := retroLabel(0); got != "off" {
		t.Errorf("retroLabel(0) = %q, want off", got)
	}
	if got := retroLabel(1); got != "11.0k" {
		t.Errorf("retroLabel(1) = %q, want 11.0k", got)
	}
	if got := retroLabel(5); got != "689" {
		t.Errorf("retroLabel(5) = %q, want 689", got)
	}
}

func TestSyncLyricsActive(t *testing.T) {
	a := testApp()
	a.lines = []lyrics.Line{{Time: 0, Text: "a"}, {Time: 5e9, Text: "b"}}
	a.synced = true
	a.activeIdx = -1
	// Nil player leaves activeIdx unchanged.
	a.syncLyricsActive()
	if a.activeIdx != -1 {
		t.Fatalf("activeIdx with nil player = %d, want -1", a.activeIdx)
	}
	// Plain lyrics reset activeIdx.
	a.synced = false
	a.activeIdx = 1
	a.syncLyricsActive()
	if a.activeIdx != -1 {
		t.Fatalf("activeIdx for plain lyrics = %d, want -1", a.activeIdx)
	}
}

func TestPlaylistKeyEntryPoints(t *testing.T) {
	a := testApp()
	a.mqPlRow = NewMarquee("", marqueeSep)
	a.nameInput = textinput.New()
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	a.playlists = []store.Playlist{{ID: "p1", Name: "Mix"}}
	a.plTracks = []library.Track{{ID: "t1", Title: "one"}, {ID: "t2", Title: "two"}}
	a.trackCursor = 0

	// handlePlaylistTracksKey: j moves down, Esc returns to the list level.
	a.handlePlaylistTracksKey(runeMsg("j"))
	if a.trackCursor != 1 {
		t.Fatalf("trackCursor after j = %d, want 1", a.trackCursor)
	}
	a.handlePlaylistTracksKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.depth != playlistDepthList {
		t.Fatalf("depth after Esc = %v, want list", a.depth)
	}

	// handlePlaylistListKey: navigation within the playlist list.
	a.depth = playlistDepthList
	a.playlists = []store.Playlist{{ID: "p1", Name: "A"}, {ID: "p2", Name: "B"}}
	a.listCursor = 0
	a.handlePlaylistListKey(runeMsg("j"))
	if a.listCursor != 1 {
		t.Fatalf("listCursor after j = %d, want 1", a.listCursor)
	}

	// handlePlaylistKey dispatches through the same active scopes.
	a.depth = playlistDepthList
	a.handlePlaylistKey(runeMsg("k"))
	if a.listCursor != 0 {
		t.Fatalf("listCursor after k = %d, want 0", a.listCursor)
	}
}

func TestRestorePlaylistSyncsCursorToSavedID(t *testing.T) {
	a := &App{mqPlRow: NewMarquee("", marqueeSep)}
	a.depth = playlistDepthTracks
	a.listCursor = 0
	a.restorePlaylistID = "p3"
	a.playlists = []store.Playlist{
		{ID: "p1", Name: "One"},
		{ID: "p2", Name: "Two"},
		{ID: "p3", Name: "Three"},
	}
	cmd := a.maybeRestorePlaylistTracks()
	if cmd == nil {
		t.Fatal("expected a load command for the saved playlist")
	}
	if a.listCursor != 2 {
		t.Fatalf("listCursor = %d, want 2 to match saved playlist ID", a.listCursor)
	}
	if a.currentPlaylist().ID != "p3" {
		t.Fatalf("currentPlaylist = %q, want p3", a.currentPlaylist().ID)
	}
	if a.depth != playlistDepthTracks {
		t.Fatalf("depth = %v, want tracks", a.depth)
	}
}

func TestRestorePlaylistMissingFallsBackToList(t *testing.T) {
	a := &App{mqPlRow: NewMarquee("", marqueeSep)}
	a.depth = playlistDepthTracks
	a.listCursor = 9
	a.restorePlaylistID = "gone"
	a.playlists = []store.Playlist{{ID: "p1", Name: "One"}, {ID: "p2", Name: "Two"}}
	if cmd := a.maybeRestorePlaylistTracks(); cmd != nil {
		t.Fatal("missing playlist should not issue a load command")
	}
	if a.depth != playlistDepthList {
		t.Fatalf("depth = %v, want playlist list", a.depth)
	}
	if a.listCursor != 1 {
		t.Fatalf("listCursor = %d, want clamped to 1", a.listCursor)
	}
	if a.restorePlaylistID != "" {
		t.Fatal("restorePlaylistID not cleared")
	}
}

func TestGroupPageNavigation(t *testing.T) {
	a := groupTestApp()
	a.W, a.H = 120, 30
	page := a.trackPageSize()
	if page < 2 {
		t.Fatalf("trackPageSize = %d, want >= 2", page)
	}

	// Two groups: page down clamps to the last group.
	a.handleGroupKey(tea.KeyMsg{Type: tea.KeyPgDown})
	if a.groupCursor != 1 {
		t.Fatalf("groupCursor after PgDn = %d, want 1 (clamped)", a.groupCursor)
	}
	// Page up from the last group clamps to 0.
	a.handleGroupKey(tea.KeyMsg{Type: tea.KeyPgUp})
	if a.groupCursor != 0 {
		t.Fatalf("groupCursor after PgUp = %d, want 0", a.groupCursor)
	}
	// Ctrl+D / Ctrl+U resolve to the same actions.
	a.handleGroupKey(tea.KeyMsg{Type: tea.KeyCtrlD})
	if a.groupCursor != 1 {
		t.Fatalf("groupCursor after Ctrl+D = %d, want 1", a.groupCursor)
	}
	a.handleGroupKey(tea.KeyMsg{Type: tea.KeyCtrlU})
	if a.groupCursor != 0 {
		t.Fatalf("groupCursor after Ctrl+U = %d, want 0", a.groupCursor)
	}
}

func TestAddToPlaylistConfirmSetsToastExpiry(t *testing.T) {
	a := updateApp(t)
	a.ovlPlaylists = []store.Playlist{{ID: "p1", Name: "Road Trip"}}
	a.ovlTrackID = "t1"
	a.ovlPlCursor = 0

	cmd := a.handleAddToPlaylistAction(actionConfirm, tea.KeyMsg{}, scopeOverlayAddList)
	if cmd == nil {
		t.Fatal("confirm did not return an add command")
	}
	if a.statusMsg != fmt.Sprintf(T("playlist_added"), "Road Trip") {
		t.Fatalf("statusMsg = %q", a.statusMsg)
	}
	if a.statusMsgExpiry.IsZero() {
		t.Fatal("confirm toast did not set an expiry")
	}
	// A tick after expiry clears the toast.
	a.statusMsgExpiry = time.Now().Add(-time.Second)
	a.Update(tickMsg(time.Now()))
	if a.statusMsg != "" {
		t.Fatalf("statusMsg = %q, want cleared after expiry", a.statusMsg)
	}
}

func TestPlaylistListPageNavigation(t *testing.T) {
	a := testApp()
	a.mqPlRow = NewMarquee("", marqueeSep)
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.W, a.H = 120, 12
	page := a.trackPageSize()
	if page < 3 {
		t.Fatalf("trackPageSize = %d, want >= 3", page)
	}
	for i := 0; i < page+4; i++ {
		a.playlists = append(a.playlists, store.Playlist{ID: "p" + string(rune('a'+i)), Name: "P" + string(rune('a'+i))})
	}

	// PgDown moves one viewport height and syncs the selected-row marquee.
	a.handlePlaylistListKey(tea.KeyMsg{Type: tea.KeyPgDown})
	if a.listCursor != page {
		t.Fatalf("listCursor after PgDn = %d, want %d", a.listCursor, page)
	}
	if got := a.playlists[a.listCursor].Name; a.mqPlRow.text != got {
		t.Fatalf("mqPlRow after PgDn = %q, want %q", a.mqPlRow.text, got)
	}
	// Second PgDown clamps to the last playlist.
	a.handlePlaylistListKey(tea.KeyMsg{Type: tea.KeyPgDown})
	if a.listCursor != len(a.playlists)-1 {
		t.Fatalf("listCursor after second PgDn = %d, want %d", a.listCursor, len(a.playlists)-1)
	}
	// Ctrl+U is equivalent to PgUp.
	a.handlePlaylistListKey(tea.KeyMsg{Type: tea.KeyCtrlU})
	if a.listCursor != len(a.playlists)-1-page {
		t.Fatalf("listCursor after Ctrl+U = %d, want %d", a.listCursor, len(a.playlists)-1-page)
	}
	a.handlePlaylistListKey(tea.KeyMsg{Type: tea.KeyPgUp})
	if a.listCursor != 0 {
		t.Fatalf("listCursor after PgUp = %d, want 0", a.listCursor)
	}
	// Page up on the first item clamps at 0.
	a.handlePlaylistListKey(tea.KeyMsg{Type: tea.KeyPgUp})
	if a.listCursor != 0 {
		t.Fatalf("listCursor after PgUp at top = %d, want 0", a.listCursor)
	}

	// Empty list is a safe no-op.
	b := testApp()
	b.mqPlRow = NewMarquee("", marqueeSep)
	b.activeTab = tabPlaylist
	b.depth = playlistDepthList
	b.handlePlaylistListKey(tea.KeyMsg{Type: tea.KeyPgDown})
	b.handlePlaylistListKey(tea.KeyMsg{Type: tea.KeyPgUp})
	if b.listCursor != 0 {
		t.Fatalf("empty playlist list cursor = %d, want 0", b.listCursor)
	}
}

func TestDeletePlaylistConfirmLocksTarget(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	plA, err := st.CreatePlaylist("Alpha")
	if err != nil {
		t.Fatal(err)
	}
	plB, err := st.CreatePlaylist("Beta")
	if err != nil {
		t.Fatal(err)
	}

	a := testApp()
	a.W, a.H = 100, 30
	a.activeTab = tabPlaylist
	a.st = st
	a.playlists = []store.Playlist{plA, plB}
	a.listCursor = 0
	a.mqPlRow = NewMarquee("", marqueeSep)

	// Open the delete confirm on Alpha.
	a.handlePlaylistKey(runeMsg("d"))
	if a.activeOvl != overlayDeletePlaylist || a.deletePlaylistID != plA.ID {
		t.Fatalf("overlay=%v target=%q, want delete confirm for Alpha", a.activeOvl, a.deletePlaylistID)
	}
	out := a.render()
	if !strings.Contains(out, "Alpha") {
		t.Fatalf("confirm overlay does not show locked playlist name:\n%s", out)
	}

	// List refresh moves the cursor to Beta while the overlay is open.
	a.Update(playlistsLoadedMsg{playlists: []store.Playlist{plB, plA}})
	// Force the cursor onto a different playlist to simulate a clamp/move.
	a.listCursor = 0
	if a.render(); !strings.Contains(a.render(), "Alpha") {
		t.Fatal("confirm overlay no longer shows locked playlist after list refresh")
	}

	cmd := a.handleDeletePlaylistKey(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("confirm did not issue a delete command")
	}
	msg := cmd().(playlistsLoadedMsg)
	if msg.err != nil {
		t.Fatal(msg.err)
	}
	pls, _ := st.GetPlaylists()
	for _, p := range pls {
		if p.ID == plA.ID {
			t.Fatalf("locked playlist Alpha still exists after confirm: %+v", pls)
		}
	}
	foundB := false
	for _, p := range pls {
		if p.ID == plB.ID {
			foundB = true
		}
	}
	if !foundB {
		t.Fatalf("Beta was deleted instead of Alpha: %+v", pls)
	}
}

func TestRenamePlaylistLocksTargetDuringInput(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	plA, err := st.CreatePlaylist("Alpha")
	if err != nil {
		t.Fatal(err)
	}
	plB, err := st.CreatePlaylist("Beta")
	if err != nil {
		t.Fatal(err)
	}

	a := testApp()
	a.st = st
	a.activeTab = tabPlaylist
	a.playlists = []store.Playlist{plA, plB}
	a.listCursor = 0
	a.nameInput = textinput.New()
	a.mqPlRow = NewMarquee("", marqueeSep)

	a.handlePlaylistKey(tea.KeyMsg{Type: tea.KeyF2})
	if a.inputMode != playlistInputRename || a.renamePlaylistID != plA.ID {
		t.Fatalf("rename not armed for Alpha: mode=%v id=%q", a.inputMode, a.renamePlaylistID)
	}
	// Playlist list refresh reorders the list while the input is open.
	a.Update(playlistsLoadedMsg{playlists: []store.Playlist{plB, plA}})
	a.listCursor = 0 // now points at Beta
	a.nameInput.SetValue("Alpha Renamed")
	cmd := a.handleNameInputAction(actionCommitName, tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("commit did not issue a rename command")
	}
	if msg := cmd().(playlistsLoadedMsg); msg.err != nil {
		t.Fatal(msg.err)
	}
	pls, _ := st.GetPlaylists()
	names := map[string]string{}
	for _, p := range pls {
		names[p.ID] = p.Name
	}
	if names[plA.ID] != "Alpha Renamed" {
		t.Fatalf("Alpha name = %q, want renamed", names[plA.ID])
	}
	if names[plB.ID] != "Beta" {
		t.Fatalf("Beta was renamed to %q", names[plB.ID])
	}
}

func TestGroupListRowsMatchPanelWidthForIconSets(t *testing.T) {
	restoreLangIcons(t)
	oldLang := ActiveLang()
	t.Cleanup(func() { SetLang(oldLang) })
	SetLang(LangEN)

	const innerW = 50
	for _, set := range []iconSet{iconSetNerdFont, iconSetEmoji, iconSetPlain} {
		setIconSet(set)
		for _, view := range []libraryView{libraryViewAlbums, libraryViewArtists} {
			a := groupTestApp()
			a.view = view
			out := auditANSI.ReplaceAllString(a.renderGroupList(innerW, 10), "")
			for _, line := range strings.Split(out, "\n") {
				if !strings.Contains(line, "│") {
					continue
				}
				if got := strWidth(line); got != innerW+2 {
					t.Errorf("set=%v view=%v row width = %d, want %d: %q", set, view, got, innerW+2, line)
				}
			}
		}
	}
}

func TestOpenPlaylistClearsPreviousPlaylistTracks(t *testing.T) {
	a := testApp()
	a.mqRow = NewMarquee("", marqueeSep)
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.playlists = []store.Playlist{{ID: "p1", Name: "One"}, {ID: "p2", Name: "Two"}}
	a.plTracks = []library.Track{{ID: "old", Title: "Old Song"}}
	a.trackCursor = 0
	a.syncPlaylistTrackMarquee()
	a.listCursor = 1

	cmd := a.handlePlaylistListAction(actionOpenPlaylist, tea.KeyMsg{})
	if cmd == nil {
		t.Fatal("open playlist returned no load command")
	}
	if len(a.plTracks) != 0 {
		t.Fatalf("plTracks after open = %d tracks, want cleared", len(a.plTracks))
	}
	if a.mqRow.text != "" {
		t.Fatalf("row marquee after open = %q, want empty", a.mqRow.text)
	}
}

func TestPlayActionOnHiddenCurrentTrackPlaysCursor(t *testing.T) {
	a := testApp(
		library.Track{ID: "t1", Title: "One", Artist: "A", Album: "X"},
		library.Track{ID: "t2", Title: "Two", Artist: "B", Album: "Y"},
	)
	a.searchInput.SetValue("Two")
	a.applyFilter()
	if a.filteredLen() != 1 {
		t.Fatalf("filtered tracks = %d, want 1", a.filteredLen())
	}
	a.currentTrack = &library.Track{ID: "hidden", Title: "Hidden", Artist: "H", Album: "Z"}
	a.cursorPos = 0
	a.currentView = viewNormal

	ctx := a.localTrackListCtx()
	cmd := a.handleSharedTrackListAction(ctx, actionPlay, tea.KeyMsg{})
	if a.currentView == viewFullscreen {
		t.Fatal("play on a different cursor track entered fullscreen")
	}
	if cmd == nil {
		t.Fatal("play did not return a play command")
	}
	// testApp has no audio player, so the command is a non-nil no-op rather
	// than a playResultMsg; returning any command (not entering fullscreen)
	// proves the cursor track was selected for playback.

	// When the cursor track is the current track, play enters fullscreen.
	a.currentTrack = &library.Track{ID: "t2", Title: "Two"}
	if cmd := a.handleSharedTrackListAction(ctx, actionPlay, tea.KeyMsg{}); cmd != nil {
		t.Fatal("play on current track returned a command instead of entering fullscreen")
	}
	if a.currentView != viewFullscreen {
		t.Fatal("second play on current track did not enter fullscreen")
	}
}

func TestInfoOverlayShowsSelectedTrack(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	a := testApp(
		library.Track{ID: "t1", Title: "Playing Song", Artist: "A", Album: "X", Path: "/m/a.mp3"},
		library.Track{ID: "t2", Title: "Selected Song", Artist: "B", Album: "Y", Path: "/m/b.mp3"},
	)
	a.W, a.H = 100, 30
	a.activeTab = tabLocal
	a.view = libraryViewTracks
	a.currentTrack = &a.tracks[0]
	a.cursorPos = 1
	a.activeOvl = overlayInfo
	out := auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if !strings.Contains(out, "Selected Song") {
		t.Fatalf("info overlay missing selected track:\n%s", out)
	}
	if strings.Contains(out, "Playing Song") {
		t.Fatalf("info overlay showed playing track instead of selection:\n%s", out)
	}

	// Playlist track level uses the playlist track cursor.
	plTrack := library.Track{ID: "pt", Title: "Playlist Pick", Artist: "P", Album: "Q", Path: "/m/p.mp3"}
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	a.playlists = []store.Playlist{{ID: "p1", Name: "P1"}}
	a.plTracks = []library.Track{plTrack}
	a.trackCursor = 0
	out = auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if !strings.Contains(out, "Playlist Pick") {
		t.Fatalf("info overlay in playlist view missing playlist track:\n%s", out)
	}

	// Group view uses the selected group's first track.
	a.activeTab = tabLocal
	a.view = libraryViewAlbums
	a.rebuildGroups()
	a.groupCursor = 1
	out = auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if !strings.Contains(out, "Selected Song") {
		t.Fatalf("info overlay in group view missing group track:\n%s", out)
	}
	if a.infoTarget() == nil || a.infoTarget().ID != "t2" {
		t.Fatalf("infoTarget = %+v, want t2", a.infoTarget())
	}
}

func TestAddToPlaylistPickerNavigation(t *testing.T) {
	a := testApp()
	a.W, a.H = 100, 20
	a.activeOvl = overlayAddToPlaylist
	page := a.overlayBodyAvail()
	if page < 2 {
		t.Fatalf("overlayBodyAvail = %d, want >= 2", page)
	}
	for i := 0; i < page+3; i++ {
		a.ovlPlaylists = append(a.ovlPlaylists, store.Playlist{ID: "p" + string(rune('a'+i)), Name: "P" + string(rune('a'+i))})
	}
	a.ovlPlCursor = 0

	a.handleAddToPlaylistKey(tea.KeyMsg{Type: tea.KeyPgDown})
	if a.ovlPlCursor != page {
		t.Fatalf("ovlPlCursor after PgDn = %d, want %d", a.ovlPlCursor, page)
	}
	a.handleAddToPlaylistKey(tea.KeyMsg{Type: tea.KeyCtrlD})
	if a.ovlPlCursor != len(a.ovlPlaylists)-1 {
		t.Fatalf("ovlPlCursor after Ctrl+D = %d, want clamped %d", a.ovlPlCursor, len(a.ovlPlaylists)-1)
	}
	a.handleAddToPlaylistKey(tea.KeyMsg{Type: tea.KeyCtrlU})
	if a.ovlPlCursor != len(a.ovlPlaylists)-1-page {
		t.Fatalf("ovlPlCursor after Ctrl+U = %d, want %d", a.ovlPlCursor, len(a.ovlPlaylists)-1-page)
	}
	a.handleAddToPlaylistKey(runeMsg("g"))
	if a.ovlPlCursor != 0 {
		t.Fatalf("ovlPlCursor after g = %d, want 0", a.ovlPlCursor)
	}
	a.handleAddToPlaylistKey(runeMsg("G"))
	if a.ovlPlCursor != len(a.ovlPlaylists)-1 {
		t.Fatalf("ovlPlCursor after G = %d, want %d", a.ovlPlCursor, len(a.ovlPlaylists)-1)
	}
	// Selected row must stay visible after jumping to the last item.
	if a.ovlScrollRow == 0 {
		t.Fatal("overlay scroll did not follow the cursor to the last item")
	}
	// Empty list is a safe no-op.
	b := testApp()
	b.activeOvl = overlayAddToPlaylist
	b.handleAddToPlaylistKey(tea.KeyMsg{Type: tea.KeyPgDown})
	b.handleAddToPlaylistKey(runeMsg("G"))
	if b.ovlPlCursor != 0 {
		t.Fatalf("empty picker cursor = %d, want 0", b.ovlPlCursor)
	}
}

func TestSearchPlayPreservesCursorAcrossFormatToggle(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	a := testApp(
		library.Track{ID: "t1", Title: "Blue One", Artist: "A", Album: "X", FileFormat: "FLAC"},
		library.Track{ID: "t2", Title: "Blue Two", Artist: "B", Album: "Y", FileFormat: "MP3"},
		library.Track{ID: "t3", Title: "Blue Three", Artist: "C", Album: "Z", FileFormat: "MP3"},
	)
	a.W, a.H = 100, 30
	a.activeTab = tabLocal
	a.handleKey(runeMsg("/"))
	a.handleKey(runeMsg("b"))
	if a.filteredLen() != 3 {
		t.Fatalf("filteredLen = %d, want 3", a.filteredLen())
	}
	a.handleKey(tea.KeyMsg{Type: tea.KeyDown})
	if a.cursorPos != 1 {
		t.Fatalf("cursorPos after down = %d, want 1", a.cursorPos)
	}
	a.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.activeOvl != overlayNone {
		t.Fatalf("activeOvl after search play = %v, want none", a.activeOvl)
	}
	if a.lastQuery != "b" {
		t.Fatalf("lastQuery = %q after search play, want %q", a.lastQuery, "b")
	}
	// Toggling the format preference re-runs applyFilter; the cursor must not
	// jump back to the first result.
	a.activeOvl = overlaySettings
	a.settingsActive = settingsFieldFormat
	a.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.filteredLen() != 3 {
		t.Fatalf("filteredLen after format toggle = %d, want 3", a.filteredLen())
	}
	if a.cursorPos != 1 {
		t.Fatalf("cursorPos after format toggle = %d, want preserved 1", a.cursorPos)
	}
	// Typing a new query still jumps to the first result.
	a.activeOvl = overlayNone
	a.handleKey(runeMsg("/"))
	a.handleKey(runeMsg("t"))
	if a.cursorPos != 0 {
		t.Fatalf("cursorPos after new query = %d, want 0", a.cursorPos)
	}
}

func TestSearchAndAddResultsPageByVisibleRows(t *testing.T) {
	a := testApp()
	a.W, a.H = 120, 20
	innerH := a.panelInnerH()
	if got, want := a.searchPageSize(), innerH-3; got != want {
		t.Errorf("searchPageSize = %d, want %d", got, want)
	}
	if got, want := a.addTracksPageSize(), innerH-5; got != want {
		t.Errorf("addTracksPageSize = %d, want %d", got, want)
	}
	if a.searchPageSize() >= a.trackPageSize() {
		t.Errorf("searchPageSize %d must be smaller than trackPageSize %d", a.searchPageSize(), a.trackPageSize())
	}
	if a.addTracksPageSize() >= a.searchPageSize() {
		t.Errorf("addTracksPageSize %d must be smaller than searchPageSize %d", a.addTracksPageSize(), a.searchPageSize())
	}
	// Tiny terminals clamp both page sizes to at least one row.
	b := testApp()
	b.W, b.H = 120, 5
	if b.searchPageSize() < 1 || b.addTracksPageSize() < 1 {
		t.Fatalf("page sizes not clamped: search=%d add=%d", b.searchPageSize(), b.addTracksPageSize())
	}
}

func TestSearchAndAddResultsPageNavigation(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	var tracks []library.Track
	for i := 0; i < 30; i++ {
		tracks = append(tracks, library.Track{
			ID: fmt.Sprintf("t%d", i), Title: fmt.Sprintf("Song %02d", i),
		})
	}
	a := testApp(tracks...)
	a.activeTab = tabLocal
	a.W, a.H = 120, 20
	page := a.searchPageSize()
	if page < 2 {
		t.Fatalf("searchPageSize = %d, want >= 2", page)
	}
	a.handleKey(runeMsg("/"))
	a.handleKey(runeMsg("s"))
	if a.searchInput.Value() != "s" {
		t.Fatalf("search value after typing = %q, want s", a.searchInput.Value())
	}
	if a.filteredLen() != 30 {
		t.Fatalf("filteredLen = %d, want 30", a.filteredLen())
	}
	// PgDn in the search input moves the result cursor by a viewport.
	a.handleSearchKey(tea.KeyMsg{Type: tea.KeyPgDown})
	if a.cursorPos != page {
		t.Fatalf("cursorPos after PgDn = %d, want %d", a.cursorPos, page)
	}
	if want := rowMidText(a.filteredTrack(a.cursorPos)); a.mqRow.text != want {
		t.Fatalf("mqRow after PgDn = %q, want %q", a.mqRow.text, want)
	}
	// Ctrl+D is equivalent; a second page clamps at the last result.
	a.handleSearchKey(tea.KeyMsg{Type: tea.KeyCtrlD})
	if a.cursorPos != 2*page {
		t.Fatalf("cursorPos after Ctrl+D = %d, want %d", a.cursorPos, 2*page)
	}
	a.handleSearchKey(tea.KeyMsg{Type: tea.KeyCtrlD})
	if a.cursorPos != len(tracks)-1 {
		t.Fatalf("cursorPos after clipping Ctrl+D = %d, want clamped %d", a.cursorPos, len(tracks)-1)
	}
	a.handleSearchKey(tea.KeyMsg{Type: tea.KeyCtrlU})
	if a.cursorPos != len(tracks)-1-page {
		t.Fatalf("cursorPos after Ctrl+U = %d, want %d", a.cursorPos, len(tracks)-1-page)
	}
	a.handleSearchKey(tea.KeyMsg{Type: tea.KeyPgUp})
	a.handleSearchKey(tea.KeyMsg{Type: tea.KeyPgUp})
	if a.cursorPos != 0 {
		t.Fatalf("cursorPos after paging to top = %d, want 0", a.cursorPos)
	}
	// The input text is untouched by paging keys.
	if a.searchInput.Value() != "s" {
		t.Fatalf("search value changed to %q", a.searchInput.Value())
	}

	// Add-tracks panel pages through its results the same way.
	b := testApp(tracks...)
	b.W, b.H = 120, 20
	b.activeTab = tabPlaylist
	b.depth = playlistDepthTracks
	b.playlists = []store.Playlist{{ID: "p", Name: "P"}}
	b.addingTracks = true
	b.addInput = textinput.New()
	b.applyAddFilter()
	b.addCursor = 0
	addPage := b.addTracksPageSize()
	b.handleAddTracksKey(tea.KeyMsg{Type: tea.KeyPgDown})
	if b.addCursor != addPage {
		t.Fatalf("addCursor after PgDn = %d, want %d", b.addCursor, addPage)
	}
	b.handleAddTracksKey(tea.KeyMsg{Type: tea.KeyPgDown})
	b.handleAddTracksKey(tea.KeyMsg{Type: tea.KeyPgDown})
	if b.addCursor != len(tracks)-1 {
		t.Fatalf("addCursor after clipping PgDn = %d, want clamped %d", b.addCursor, len(tracks)-1)
	}
	b.handleAddTracksKey(tea.KeyMsg{Type: tea.KeyPgUp})
	if b.addCursor != len(tracks)-1-addPage {
		t.Fatalf("addCursor after PgUp = %d, want %d", b.addCursor, len(tracks)-1-addPage)
	}
	b.handleAddTracksKey(tea.KeyMsg{Type: tea.KeyPgUp})
	b.handleAddTracksKey(tea.KeyMsg{Type: tea.KeyPgUp})
	if b.addCursor != 0 {
		t.Fatalf("addCursor after paging to top = %d, want 0", b.addCursor)
	}
	if b.addInput.Value() != "" {
		t.Fatalf("add input value changed to %q", b.addInput.Value())
	}
}

func TestSearchCancelRestoresDrilldown(t *testing.T) {
	a := groupTestApp()
	a.mqRow = NewMarquee("", marqueeSep)
	a.groupCursor = 1 // Beta -> b1 (Three)
	a.handleGroupKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.drilldown == nil || a.filteredLen() != 1 {
		t.Fatalf("drilldown=%v len=%d, want Beta tracks", a.drilldown, a.filteredLen())
	}
	// Search the whole library from inside the drilldown.
	a.handleKey(runeMsg("/"))
	for _, k := range []string{"o", "n", "e"} {
		a.handleKey(runeMsg(k))
	}
	if a.filteredLen() != 1 || a.filteredTrack(0).ID != "a1" {
		t.Fatalf("search results = %d %+v, want whole-library match a1", a.filteredLen(), a.filteredTrack(0))
	}
	a.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayNone {
		t.Fatalf("activeOvl = %v after Esc, want none", a.activeOvl)
	}
	if a.drilldown == nil || a.view != libraryViewTracks {
		t.Fatalf("drilldown=%v view=%v after cancel, want restored drilldown", a.drilldown, a.view)
	}
	if a.filteredLen() != 1 || a.filteredTrack(0).ID != "b1" {
		t.Fatalf("restored drilldown tracks = %d %+v, want b1 only", a.filteredLen(), a.filteredTrack(0))
	}
	// Esc again leaves the drilldown back to the Albums view.
	a.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.drilldown != nil || a.view != libraryViewAlbums {
		t.Fatalf("second Esc: drilldown=%v view=%v, want albums", a.drilldown, a.view)
	}
}

func TestSearchOpenFromGroupViewShowsInputImmediately(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	a := groupTestApp()
	a.activeTab = tabLocal
	a.W, a.H = 100, 24
	a.groupCursor = 1
	a.handleKey(runeMsg("/"))
	if a.activeOvl != overlaySearch {
		t.Fatalf("activeOvl = %v, want search overlay", a.activeOvl)
	}
	if a.view != libraryViewTracks {
		t.Fatalf("view = %v after opening search, want tracks immediately", a.view)
	}
	out := auditANSI.ReplaceAllString(a.render(), "")
	if !strings.Contains(out, "❮Enter❯ Play") {
		t.Fatalf("search input footer not visible right after opening search:\n%s", out)
	}
	// Cancelling without typing restores the grouped view and cursor.
	a.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayNone {
		t.Fatalf("activeOvl = %v after Esc, want none", a.activeOvl)
	}
	if a.view != libraryViewAlbums {
		t.Fatalf("view = %v after cancel, want albums", a.view)
	}
	if a.groupCursor != 1 {
		t.Fatalf("groupCursor = %d after cancel, want 1", a.groupCursor)
	}

	// Opening search from a drilldown shows the full library results at once.
	b := groupTestApp()
	b.activeTab = tabLocal
	b.W, b.H = 100, 24
	b.groupCursor = 1 // Beta -> b1
	b.handleGroupKey(tea.KeyMsg{Type: tea.KeyEnter})
	if b.drilldown == nil || b.filteredLen() != 1 {
		t.Fatalf("setup: drilldown=%v len=%d", b.drilldown, b.filteredLen())
	}
	b.handleKey(runeMsg("/"))
	if b.view != libraryViewTracks || b.drilldown != nil {
		t.Fatalf("view=%v drilldown=%v after opening search", b.view, b.drilldown)
	}
	if b.filteredLen() != 3 {
		t.Fatalf("filteredLen = %d after opening search from drilldown, want full library 3", b.filteredLen())
	}
	b.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	if b.drilldown == nil || b.filteredLen() != 1 || b.filteredTrack(0).ID != "b1" {
		t.Fatalf("after cancel: drilldown=%v len=%d, want restored Beta drilldown", b.drilldown, b.filteredLen())
	}
}

func TestGroupViewSearchSwitchesToTracksAndRestores(t *testing.T) {
	a := groupTestApp()
	if got, ok := a.resolveAction(runeMsg("/")); !ok || got != actionSearch {
		t.Fatalf("group view / resolved to %q, want %s", got, actionSearch)
	}
	a.handleKey(runeMsg("/"))
	if a.activeOvl != overlaySearch {
		t.Fatalf("activeOvl = %v, want search overlay", a.activeOvl)
	}
	for _, k := range []string{"B", "e", "t", "a"} {
		a.handleKey(runeMsg(k))
	}
	if a.view != libraryViewTracks {
		t.Fatalf("view = %v during group search, want tracks", a.view)
	}
	if a.filteredLen() != 1 || a.filteredTrack(0).ID != "b1" {
		t.Fatalf("filtered result = %d %+v, want b1", a.filteredLen(), a.filteredTrack(0))
	}
	a.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayNone {
		t.Fatalf("activeOvl = %v after Esc, want none", a.activeOvl)
	}
	if a.view != libraryViewAlbums {
		t.Fatalf("view = %v after cancel, want albums", a.view)
	}
	if a.filteredLen() != 3 {
		t.Fatalf("filteredLen = %d after cancel, want 3", a.filteredLen())
	}
}

func TestGroupSearchCancelPreservesGroupCursor(t *testing.T) {
	a := groupTestApp()
	a.groupCursor = 1 // Beta
	a.handleKey(runeMsg("/"))
	for _, k := range []string{"t", "h"} {
		a.handleKey(runeMsg(k))
	}
	if a.view != libraryViewTracks {
		t.Fatalf("view during group search = %v, want tracks", a.view)
	}
	a.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.view != libraryViewAlbums {
		t.Fatalf("view after cancel = %v, want albums", a.view)
	}
	if a.groupCursor != 1 {
		t.Fatalf("groupCursor after cancel = %d, want preserved 1", a.groupCursor)
	}
	if a.filteredLen() != 3 {
		t.Fatalf("filteredLen after cancel = %d, want 3", a.filteredLen())
	}
}

func TestViewTracksAfterDrilldownRefreshesRowMarquee(t *testing.T) {
	a := groupTestApp()
	a.mqRow = NewMarquee("", marqueeSep)
	a.groupCursor = 1 // Beta -> b1 (Three)
	a.handleGroupKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.drilldown == nil || a.view != libraryViewTracks {
		t.Fatalf("drilldown=%v view=%v, want drilled tracks", a.drilldown, a.view)
	}
	if a.mqRow.text == "" {
		t.Fatal("row marquee empty after drilldown")
	}
	a.handleKey(runeMsg("1"))
	if a.drilldown != nil {
		t.Fatal("1 after drilldown did not clear drilldown")
	}
	if a.view != libraryViewTracks {
		t.Fatalf("view = %v, want tracks", a.view)
	}
	if a.filteredLen() != 3 {
		t.Fatalf("filteredLen = %d, want full library 3", a.filteredLen())
	}
	cur := a.cursorTrack()
	if cur == nil {
		t.Fatal("no cursor track after returning to full list")
	}
	if want := rowMidText(*cur); a.mqRow.text != want {
		t.Fatalf("row marquee = %q, want %q", a.mqRow.text, want)
	}
}

func TestQueueOverlayRendersOnlyVisibleRows(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	tracks := make([]library.Track, 50)
	ids := make([]string, 50)
	for i := range tracks {
		tracks[i] = library.Track{ID: fmt.Sprintf("t%d", i), Title: fmt.Sprintf("Track %d", i), Artist: "A"}
		ids[i] = tracks[i].ID
	}
	a := testApp(tracks...)
	a.W, a.H = 80, 16
	a.activeOvl = overlayQueue
	a.ids = ids
	a.cursor = 0
	a.ovlScrollRow = 0

	out := auditANSI.ReplaceAllString(a.renderQueueOverlay(), "")
	if !strings.Contains(out, "Track 0 ") {
		t.Fatalf("first visible row missing:\n%s", out)
	}
	if strings.Contains(out, "Track 49") {
		t.Fatalf("off-screen row rendered in queue overlay:\n%s", out)
	}

	// Scrolling to the last item renders the tail and drops the head.
	a.cursor = len(a.ids) - 1
	a.keepQueueCursorVisible()
	out = auditANSI.ReplaceAllString(a.renderQueueOverlay(), "")
	if !strings.Contains(out, "Track 49") {
		t.Fatalf("last row missing after scrolling:\n%s", out)
	}
	if strings.Contains(out, "Track 0 ") {
		t.Fatalf("off-screen head row rendered after scrolling:\n%s", out)
	}
}

func TestScrollableOverlayLazyOnlyBuildsVisibleRows(t *testing.T) {
	a := testApp()
	a.W, a.H = 80, 12
	calls := 0
	a.renderScrollableOverlayLazy(
		[]string{"TITLE", "DIV"},
		100,
		func(i int) string { calls++; return fmt.Sprintf("row %d", i) },
		[]string{"DIV", "HINT"},
		40,
	)
	if calls < 1 || calls > 4 {
		t.Fatalf("rowAt called %d times for a 12-row terminal, want only visible rows", calls)
	}
}

func TestQueuePopClampsCursor(t *testing.T) {
	a := testApp(
		library.Track{ID: "t1", Title: "One"},
		library.Track{ID: "t2", Title: "Two"},
	)
	a.W, a.H = 100, 20
	a.ids = []string{"t1", "t2"}
	a.cursor = 1
	a.activeOvl = overlayQueue
	if got := a.popPlayableQueueID(); got != "t1" {
		t.Fatalf("popped = %q, want t1", got)
	}
	if len(a.ids) != 1 || a.ids[0] != "t2" {
		t.Fatalf("remaining queue = %v, want [t2]", a.ids)
	}
	if a.cursor != 0 {
		t.Fatalf("cursor = %d after pop, want clamped to 0", a.cursor)
	}
	// Last remaining item still highlighted in the queue overlay.
	out := auditANSI.ReplaceAllString(a.renderQueueOverlay(), "")
	if !strings.Contains(out, "Two") {
		t.Fatalf("queue overlay lost remaining track:\n%s", out)
	}
}

func TestQueueOpenKeepsAndClampsCursor(t *testing.T) {
	a := testApp(
		library.Track{ID: "t1", Title: "One"},
		library.Track{ID: "t2", Title: "Two"},
		library.Track{ID: "t3", Title: "Three"},
	)
	a.ids = []string{"t1", "t2", "t3"}
	a.W, a.H = 100, 20

	// Select the second item, close, and reopen: selection is preserved.
	a.handleKey(runeMsg("4"))
	a.handleQueueKey(runeMsg("j"))
	if a.cursor != 1 {
		t.Fatalf("cursor after j = %d, want 1", a.cursor)
	}
	a.handleQueueKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayNone {
		t.Fatalf("Esc did not close queue overlay")
	}
	a.handleKey(runeMsg("4"))
	if a.activeOvl != overlayQueue {
		t.Fatalf("4 did not reopen queue overlay")
	}
	if a.cursor != 1 {
		t.Fatalf("cursor after reopen = %d, want 1", a.cursor)
	}

	// A queue that shrank below the saved cursor is clamped on open.
	a.handleQueueKey(tea.KeyMsg{Type: tea.KeyEsc})
	a.cursor = 5
	a.ids = a.ids[:2]
	a.handleKey(runeMsg("4"))
	if a.cursor != 1 {
		t.Fatalf("cursor after clamp = %d, want 1", a.cursor)
	}

	// An empty queue resets the cursor to 0.
	a.handleQueueKey(tea.KeyMsg{Type: tea.KeyEsc})
	a.ids = nil
	a.handleKey(runeMsg("4"))
	if a.cursor != 0 || a.ovlScrollRow != 0 {
		t.Fatalf("empty queue open: cursor=%d scroll=%d, want 0/0", a.cursor, a.ovlScrollRow)
	}
}

func TestSearchClearingQueryKeepsSearchOpen(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	a := groupTestApp()
	a.activeTab = tabLocal
	a.W, a.H = 100, 24
	a.groupCursor = 1 // Beta
	a.handleKey(runeMsg("/"))
	a.handleKey(runeMsg("B"))
	a.handleKey(runeMsg("e"))
	if a.filteredLen() != 1 {
		t.Fatalf("filteredLen after Be = %d, want 1", a.filteredLen())
	}
	// Backspace the query away: the search box stays open and the flat view
	// stays active until the user cancels.
	a.handleKey(tea.KeyMsg{Type: tea.KeyBackspace})
	a.handleKey(tea.KeyMsg{Type: tea.KeyBackspace})
	if a.searchInput.Value() != "" {
		t.Fatalf("search input = %q, want empty", a.searchInput.Value())
	}
	if a.activeOvl != overlaySearch {
		t.Fatalf("activeOvl = %v, want search overlay while input is focused", a.activeOvl)
	}
	if a.view != libraryViewTracks {
		t.Fatalf("view = %v after clearing query, want tracks (search still open)", a.view)
	}
	if a.filteredLen() != 3 {
		t.Fatalf("filteredLen after clearing query = %d, want full library 3", a.filteredLen())
	}
	out := auditANSI.ReplaceAllString(a.render(), "")
	if !strings.Contains(out, "❮Enter❯ Play") {
		t.Fatalf("search footer disappeared after clearing the query:\n%s", out)
	}
	// Esc then restores the grouped view and cursor.
	a.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayNone {
		t.Fatalf("activeOvl = %v after Esc, want none", a.activeOvl)
	}
	if a.view != libraryViewAlbums || a.groupCursor != 1 {
		t.Fatalf("after Esc: view=%v groupCursor=%d, want albums/1", a.view, a.groupCursor)
	}
}

func TestSearchClearingQueryInDrilldownKeepsSearchOpen(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	a := groupTestApp()
	a.activeTab = tabLocal
	a.W, a.H = 100, 24
	a.groupCursor = 1 // Beta -> b1
	a.handleGroupKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.drilldown == nil || a.filteredLen() != 1 {
		t.Fatalf("setup: drilldown=%v len=%d", a.drilldown, a.filteredLen())
	}
	a.handleKey(runeMsg("/"))
	a.handleKey(runeMsg("o"))
	if a.view != libraryViewTracks || a.drilldown != nil {
		t.Fatalf("view=%v drilldown=%v while searching from drilldown", a.view, a.drilldown)
	}
	a.handleKey(tea.KeyMsg{Type: tea.KeyBackspace})
	if a.activeOvl != overlaySearch {
		t.Fatalf("activeOvl = %v after clearing query, want search overlay", a.activeOvl)
	}
	if a.view != libraryViewTracks {
		t.Fatalf("view = %v after clearing query, want tracks", a.view)
	}
	if a.drilldown != nil || a.filteredLen() != 3 {
		t.Fatalf("after clearing query: drilldown=%v len=%d, want nil/3 (full library in search)", a.drilldown, a.filteredLen())
	}
	a.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.drilldown == nil || a.filteredLen() != 1 || a.filteredTrack(0).ID != "b1" {
		t.Fatalf("after Esc: drilldown=%v len=%d, want restored Beta drilldown", a.drilldown, a.filteredLen())
	}
}

func TestAddToPlaylistOverlayRendersOnlyVisibleRows(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	a := testApp()
	a.W, a.H = 80, 16
	a.activeOvl = overlayAddToPlaylist
	a.ovlPlaylists = make([]store.Playlist, 50)
	for i := range a.ovlPlaylists {
		a.ovlPlaylists[i] = store.Playlist{ID: fmt.Sprintf("p%d", i), Name: fmt.Sprintf("Playlist %d", i)}
	}
	a.ovlPlCursor = 0
	a.ovlScrollRow = 0
	out := auditANSI.ReplaceAllString(a.renderAddToPlaylistOverlay(), "")
	if !strings.Contains(out, "Playlist 0") {
		t.Fatalf("first visible playlist row missing:\n%s", out)
	}
	if strings.Contains(out, "Playlist 49") {
		t.Fatalf("off-screen playlist row rendered:\n%s", out)
	}
	a.ovlPlCursor = len(a.ovlPlaylists) - 1
	a.keepOvlCursorVisible()
	out = auditANSI.ReplaceAllString(a.renderAddToPlaylistOverlay(), "")
	if !strings.Contains(out, "Playlist 49") {
		t.Fatalf("last playlist row missing after scrolling:\n%s", out)
	}
	if strings.Contains(out, "Playlist 0\n") || strings.Contains(out, "Playlist 0 ") {
		t.Fatalf("off-screen head row rendered after scrolling:\n%s", out)
	}
}

func TestAddToPlaylistOverlayEmptyListStillShowsPlaceholder(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	a := testApp()
	a.W, a.H = 80, 20
	a.activeOvl = overlayAddToPlaylist
	a.ovlPlaylists = nil
	out := auditANSI.ReplaceAllString(a.renderAddToPlaylistOverlay(), "")
	if !strings.Contains(out, T("playlist_empty")) {
		t.Fatalf("empty overlay missing placeholder:\n%s", out)
	}
}

func TestPlaylistTrackSetCacheInvalidates(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	tracks := []library.Track{{ID: "t1", Title: "One"}, {ID: "t2", Title: "Two"}}
	a := testApp(tracks...)
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	a.playlists = []store.Playlist{{ID: "p1", Name: "P1"}}
	a.plTracks = []library.Track{tracks[0]}

	if !a.playlistHasTrack("t1") || a.playlistHasTrack("t2") {
		t.Fatalf("initial set wrong: t1=%v t2=%v", a.playlistHasTrack("t1"), a.playlistHasTrack("t2"))
	}
	// Replacing the slice must invalidate the cache.
	a.plTracks = []library.Track{tracks[1]}
	if a.playlistHasTrack("t1") || !a.playlistHasTrack("t2") {
		t.Fatalf("after replace: t1=%v t2=%v", a.playlistHasTrack("t1"), a.playlistHasTrack("t2"))
	}
	// Same backing array but truncated length must also invalidate.
	a.plTracks = []library.Track{tracks[1], tracks[0]}
	a.playlistHasTrack("t0")
	a.plTracks = a.plTracks[:1]
	if !a.playlistHasTrack("t2") || a.playlistHasTrack("t1") {
		t.Fatalf("after truncate: t1=%v t2=%v", a.playlistHasTrack("t1"), a.playlistHasTrack("t2"))
	}
	// Empty playlist clears the set.
	a.plTracks = nil
	if a.playlistHasTrack("t2") {
		t.Fatal("empty playlist still reports t2 present")
	}
}

func TestAddPanelCheckMarksReflectDeltaAndPlaylist(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	tracks := []library.Track{
		{ID: "t1", Title: "One", Artist: "A", Album: "Al", FileFormat: "MP3"},
		{ID: "t2", Title: "Two", Artist: "A", Album: "Al", FileFormat: "MP3"},
		{ID: "t3", Title: "Three", Artist: "A", Album: "Al", FileFormat: "MP3"},
	}
	a := testApp(tracks...)
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	a.playlists = []store.Playlist{{ID: "p1", Name: "P1"}}
	a.plTracks = []library.Track{tracks[0]}
	a.addingTracks = true
	a.addInput = textinput.New()
	a.addResults = selectTrackIndices(a.tracks, "", a.formatPref)
	a.addDelta = map[string]int{"t1": -1, "t2": 1, "t3": 0}

	check := iconCheck()
	render := func() string {
		var sb strings.Builder
		a.renderAddTrackResults(&sb, 80, 10)
		return auditANSI.ReplaceAllString(sb.String(), "")
	}
	out := render()
	lines := strings.Split(out, "\n")
	if len(lines) < 3 {
		t.Fatalf("expected 3 rows, got %d:\n%s", len(lines), out)
	}
	if !strings.HasPrefix(lines[0], "  ") {
		t.Errorf("t1 removed by delta should not show check: %q", lines[0])
	}
	if !strings.Contains(lines[1], check) {
		t.Errorf("t2 added by delta should show check: %q", lines[1])
	}
	if strings.Contains(lines[2], check) {
		t.Errorf("t3 (delta 0, not in playlist) should not show check: %q", lines[2])
	}

	// Toggling t3 adds it to the delta so the check appears next render.
	a.addCursor = 2
	if cmd := a.handleAddTracksAction(actionAddTracksToggle, runeMsg("x")); cmd == nil {
		t.Fatal("toggle did not return a command")
	}
	if a.addDelta["t3"] != 1 {
		t.Fatalf("addDelta[t3] = %d, want 1", a.addDelta["t3"])
	}
	if !strings.Contains(strings.Split(render(), "\n")[2], check) {
		t.Error("t3 check mark missing after toggle add")
	}
}

func TestRenamePlaylistConflictKeepsBothNames(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	st, err := store.Open(filepath.Join(t.TempDir(), "conflict.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	plA, err := st.CreatePlaylist("Alpha")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreatePlaylist("Beta"); err != nil {
		t.Fatal(err)
	}
	a := testApp()
	a.st = st
	a.activeTab = tabPlaylist
	a.playlists = []store.Playlist{plA, {ID: "b", Name: "Beta"}}
	a.listCursor = 0
	a.nameInput = textinput.New()
	a.mqPlRow = NewMarquee("", marqueeSep)
	a.handlePlaylistKey(tea.KeyMsg{Type: tea.KeyF2})
	a.nameInput.SetValue("Beta")
	cmd := a.handleNameInputAction(actionCommitName, tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("commit returned no command")
	}
	msg := cmd().(playlistsLoadedMsg)
	if msg.err == nil {
		t.Fatal("conflict rename returned no error")
	}
	a.Update(msg)
	if a.statusMsg == "" || !strings.Contains(a.statusMsg, "Failed to load playlists") {
		t.Fatalf("status = %q, want localized error", a.statusMsg)
	}
	// Both playlists keep their names.
	if got, err := st.GetPlaylistByName("Alpha"); err != nil || got.ID != plA.ID {
		t.Fatalf("Alpha lookup = (%+v, %v)", got, err)
	}
	if _, err := st.GetPlaylistByName("Beta"); err != nil {
		t.Fatalf("Beta lookup: %v", err)
	}
}
