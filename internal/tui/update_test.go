package tui

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/lyrics"
	"github.com/lonsty/music-tui/internal/store"
)

func updateApp(t *testing.T) *App {
	t.Helper()
	a := newGoldenApp(t)
	a.searchInput = textinput.New()
	return a
}

func TestUpdateScanDoneMsg(t *testing.T) {
	a := updateApp(t)
	a.currentTrack = &a.tracks[0]
	a.cursorPos = 4

	newTracks := []library.Track{
		{ID: "t1", Path: "/music/01.flac", Title: "Blue in Green", Artist: "Miles Davis", AlbumArtist: "Miles Davis", Album: "Kind of Blue", FileFormat: "FLAC"},
		{ID: "new", Path: "/music/new.mp3", Title: "New Song", Artist: "X", Album: "Y", FileFormat: "MP3"},
	}
	a.Update(scanDoneMsg{tracks: newTracks})
	if len(a.tracks) != 2 {
		t.Fatalf("tracks = %d, want 2", len(a.tracks))
	}
	if a.loading {
		t.Fatal("loading still true after scanDoneMsg")
	}
	if a.currentTrack == nil || a.currentTrack.ID != "t1" {
		t.Fatalf("currentTrack = %v, want retained t1", a.currentTrack)
	}
	if pos := a.filteredPos("t1"); pos < 0 {
		t.Fatal("retained track missing from filtered list")
	}

	// Reload flag shows the loaded-tracks status.
	b := updateApp(t)
	b.libScanFromReload = true
	b.Update(scanDoneMsg{tracks: newTracks})
	if b.libScanFromReload {
		t.Fatal("libScanFromReload not cleared")
	}
	if !strings.Contains(b.statusMsg, "Loaded 2 tracks") {
		t.Fatalf("statusMsg = %q, want loaded count", b.statusMsg)
	}

	// Error surfaces sync_error as a transient status message that clears
	// after the standard expiry window, restoring the normal status bar.
	c := updateApp(t)
	c.W, c.H = 100, 30
	c.Update(scanDoneMsg{tracks: newTracks, err: errors.New("disk failure")})
	if !strings.Contains(c.statusMsg, "disk failure") {
		t.Fatalf("statusMsg = %q, want sync error", c.statusMsg)
	}
	if !strings.Contains(auditANSI.ReplaceAllString(c.renderStatusBar(), ""), "disk failure") {
		t.Fatal("status bar does not show the sync error")
	}
	if c.statusMsgExpiry.IsZero() {
		t.Fatal("sync error has no expiry")
	}
	c.statusMsgExpiry = time.Now().Add(-time.Second)
	c.Update(tickMsg{})
	if c.statusMsg != "" {
		t.Fatalf("statusMsg = %q after expiry, want cleared", c.statusMsg)
	}
	bar := auditANSI.ReplaceAllString(c.renderStatusBar(), "")
	if strings.Contains(bar, "disk failure") {
		t.Fatalf("status bar still shows the cleared sync error: %q", bar)
	}
}

func TestUpdateScanDoneMsgRemovedCurrentTrack(t *testing.T) {
	a := updateApp(t)
	a.currentTrack = &a.tracks[0]
	a.Update(scanDoneMsg{tracks: []library.Track{
		{ID: "other", Path: "/music/other.mp3", Title: "Other"},
	}})
	if a.currentTrack != nil {
		t.Fatalf("currentTrack = %v, want nil after track removed", a.currentTrack)
	}
	if a.statusMsg != T("track_removed") {
		t.Fatalf("statusMsg = %q, want track_removed", a.statusMsg)
	}
}

func TestUpdateLyricsLoadedMsg(t *testing.T) {
	a := updateApp(t)
	a.currentTrack = &a.tracks[0]
	a.lyricsLoading = true
	lines := []lyrics.Line{
		{Time: 0, Text: "one"},
		{Time: time.Second, Text: "two"},
	}
	a.Update(lyricsLoadedMsg{trackID: a.currentTrack.ID, lines: lines, offset: 500 * time.Millisecond})
	if a.lyricsLoading {
		t.Fatal("lyricsLoading still true")
	}
	if !a.synced || len(a.lines) != 2 {
		t.Fatalf("synced=%v lines=%d, want synced 2 lines", a.synced, len(a.lines))
	}
	if a.offset != 500*time.Millisecond {
		t.Fatalf("offset = %v, want 500ms", a.offset)
	}
	if a.maxTextW != strWidth("tor") && a.maxTextW != strWidth("two") && a.maxTextW != strWidth("one") {
		t.Fatalf("maxTextW = %d, unexpected", a.maxTextW)
	}

	// Stale trackID is ignored.
	a.Update(lyricsLoadedMsg{trackID: "other-track", lines: []lyrics.Line{{Text: "stale"}}})
	if len(a.lines) != 2 || a.lines[0].Text == "stale" {
		t.Fatal("stale lyrics overwrote current track lines")
	}

	// Error clears lyrics and synced flag.
	a.Update(lyricsLoadedMsg{trackID: a.currentTrack.ID, err: errors.New("boom")})
	if a.lines != nil || a.synced {
		t.Fatalf("error left lines=%v synced=%v, want nil/false", a.lines, a.synced)
	}
}

func TestUpdatePlaylistsLoadedMsg(t *testing.T) {
	a := updateApp(t)
	a.listCursor = 10
	a.Update(playlistsLoadedMsg{playlists: []store.Playlist{{ID: "p1", Name: "One"}, {ID: "p2", Name: "Two"}}, successMsg: "Created X"})
	if len(a.playlists) != 2 {
		t.Fatalf("playlists = %d, want 2", len(a.playlists))
	}
	if a.listCursor != 1 {
		t.Fatalf("listCursor = %d, want clamped to 1", a.listCursor)
	}
	if a.statusMsg != "Created X" {
		t.Fatalf("statusMsg = %q, want success message", a.statusMsg)
	}

	b := updateApp(t)
	b.Update(playlistsLoadedMsg{err: errors.New("load failed")})
	if !strings.Contains(b.statusMsg, T("playlist_load_error")) {
		t.Fatalf("statusMsg = %q, want playlist load error", b.statusMsg)
	}
}

func TestUpdatePlaylistTracksLoadedMsgOnlyCurrentPlaylist(t *testing.T) {
	a := updateApp(t)
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	a.playlists = []store.Playlist{{ID: "p1", Name: "One", TrackCount: 0}, {ID: "p2", Name: "Two", TrackCount: 0}}
	a.pendingTrackAnchor = false
	tracks := []library.Track{{ID: "t1", Title: "One"}, {ID: "t2", Title: "Two"}}

	a.Update(playlistTracksLoadedMsg{playlistID: "p1", tracks: tracks, count: 2})
	if len(a.plTracks) != 2 {
		t.Fatalf("plTracks = %d, want 2", len(a.plTracks))
	}
	if a.playlists[0].TrackCount != 2 {
		t.Fatalf("playlist count = %d, want 2", a.playlists[0].TrackCount)
	}

	// Another playlist's load does not replace the visible list but updates its count.
	other := []library.Track{{ID: "t9", Title: "Nine"}}
	a.Update(playlistTracksLoadedMsg{playlistID: "p2", tracks: other, count: 1})
	if len(a.plTracks) != 2 || a.plTracks[0].ID != "t1" {
		t.Fatal("other playlist load replaced the visible track list")
	}
	if a.playlists[1].TrackCount != 1 {
		t.Fatalf("p2 count = %d, want 1", a.playlists[1].TrackCount)
	}

	// Duplicate flag sets the duplicate status message.
	a.Update(playlistTracksLoadedMsg{playlistID: "p1", tracks: tracks, count: 2, duplicate: true})
	if a.statusMsg != T("playlist_duplicate") {
		t.Fatalf("statusMsg = %q, want duplicate", a.statusMsg)
	}
}

func TestUpdateFavoriteChangedMsg(t *testing.T) {
	a := updateApp(t)
	a.currentTrack = &a.tracks[0]
	a.Update(favoriteChangedMsg{trackID: a.currentTrack.ID, trackTitle: "Blue in Green", isFavorite: true})
	if !a.isFavorite {
		t.Fatal("isFavorite not updated to true")
	}
	if a.statusMsg == "" {
		t.Fatal("missing favorite status feedback")
	}

	// Check-only message (empty title) updates flag without feedback.
	b := updateApp(t)
	b.currentTrack = &b.tracks[0]
	b.statusMsg = ""
	b.Update(favoriteChangedMsg{trackID: b.currentTrack.ID, isFavorite: true})
	if !b.isFavorite || b.statusMsg != "" {
		t.Fatalf("isFavorite=%v status=%q, want true and no message", b.isFavorite, b.statusMsg)
	}

	// Unfavoriting shows the empty-heart label.
	a.Update(favoriteChangedMsg{trackID: a.currentTrack.ID, trackTitle: "Blue in Green", isFavorite: false})
	if a.isFavorite {
		t.Fatal("isFavorite not updated to false")
	}
}

func TestUpdateFavoriteInFavoritesPlaylistReloads(t *testing.T) {
	a := updateApp(t)
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	a.playlists = []store.Playlist{{ID: store.FavoritesPlaylistID, Name: "Favorites"}}
	a.listCursor = 0
	a.currentTrack = &a.tracks[0]
	cmd := func() tea.Cmd {
		_, c := a.Update(favoriteChangedMsg{trackID: a.currentTrack.ID, trackTitle: "T", isFavorite: true})
		return c
	}()
	if cmd == nil {
		t.Fatal("favorite change in Favorites view returned no reload command")
	}
}

func TestUpdatePlaylistPlayMsg(t *testing.T) {
	a := updateApp(t)
	a.cursorPos = 0
	_, cmd := a.Update(playlistPlayMsg{tracks: []library.Track{
		{ID: "t3", Title: "So What"},
		{ID: "missing", Title: "Missing"},
	}})
	if cmd == nil {
		t.Fatal("playlist play did not return a play command")
	}
	if a.filteredLen() != 1 || a.filteredTrack(0).ID != "t3" {
		t.Fatalf("filtered = %d, want only t3", a.filteredLen())
	}
	if !strings.Contains(a.statusMsg, "1 track") {
		t.Fatalf("statusMsg = %q, want missing-track warning", a.statusMsg)
	}

	// Empty/missing tracks leave the list unchanged.
	b := updateApp(t)
	before := b.filteredLen()
	b.Update(playlistPlayMsg{tracks: []library.Track{{ID: "nope"}}})
	if b.filteredLen() != before {
		t.Fatal("no-match playlist play replaced the filtered list")
	}
	if b.statusMsg != T("no_tracks_hint") {
		t.Fatalf("statusMsg = %q, want no-tracks hint", b.statusMsg)
	}

	// Error surfaces playlist load error.
	c := updateApp(t)
	c.Update(playlistPlayMsg{err: errors.New("db down")})
	if !strings.Contains(c.statusMsg, T("playlist_load_error")) {
		t.Fatalf("statusMsg = %q, want playlist load error", c.statusMsg)
	}
}

func TestPlaylistPlayInvalidatesShuffleOrder(t *testing.T) {
	a := updateApp(t)
	a.playMode = playModeRandom
	// Stale shuffle order from a previous Local view (contains "t1", "t2").
	a.shuffleIDs = []string{"t1", "t2"}

	_, _ = a.Update(playlistPlayMsg{tracks: []library.Track{{ID: "t3", Title: "So What"}}})
	if len(a.shuffleIDs) != 0 {
		t.Fatalf("shuffleIDs = %v, want invalidated after playlist play", a.shuffleIDs)
	}

	pos, ended, ok := a.nextTrackPos()
	if !ok || ended {
		t.Fatalf("nextTrackPos = (_, %v, %v), want playable random position", ended, ok)
	}
	if got := a.filteredTrack(pos).ID; got != "t3" {
		t.Fatalf("random next = %q, want playlist track t3", got)
	}
}

func TestUpdatePlaybackEndedAndModeMessages(t *testing.T) {
	a := updateApp(t)
	a.currentTrack = &a.tracks[0]
	a.isFavorite = true
	a.Update(playbackEndedMsg{})
	if a.currentTrack != nil || a.isFavorite {
		t.Fatalf("playbackEnded: currentTrack=%v isFavorite=%v", a.currentTrack, a.isFavorite)
	}

	a.Update(playModeChangedMsg{mode: playModeRandom})
	if a.playMode != playModeRandom {
		t.Fatalf("playMode = %v, want random", a.playMode)
	}
	if len(a.shuffleIDs) != len(a.filteredIdxs) {
		t.Fatalf("shuffleIDs = %d, want %d", len(a.shuffleIDs), len(a.filteredIdxs))
	}

	a.Update(retroChangedMsg{idx: 2})
	if a.retroIdx != 2 {
		t.Fatalf("retroIdx = %d, want 2", a.retroIdx)
	}
}

func TestUpdateChipMessages(t *testing.T) {
	a := updateApp(t)
	a.chipBusy = true
	a.chipConverting = true
	a.Update(chip8DoneMsg{err: errors.New("p2chip missing")})
	if a.chipBusy || a.chipConverting {
		t.Fatal("chip flags not released on error")
	}
	if !strings.Contains(a.statusMsg, "p2chip missing") {
		t.Fatalf("statusMsg = %q, want chip failure", a.statusMsg)
	}

	b := updateApp(t)
	b.chipBusy = true
	b.chipConverting = true
	b.Update(chip8DoneMsg{originPath: "/a.mp3", chipPath: "/tmp/a.mp3"})
	if b.chipBusy {
		t.Fatal("chipBusy not released when no player")
	}
	if b.chipPath != "/tmp/a.mp3" || b.chipOrigin != "/a.mp3" {
		t.Fatalf("chip cache = %q/%q", b.chipPath, b.chipOrigin)
	}
	b.Update(chipCrossfadeDoneMsg{chipMode: true})
	if !b.chipMode {
		t.Fatal("chipMode not set on crossfade done")
	}
}

func TestUpdateTickExpiresStatusAndBrowse(t *testing.T) {
	a := updateApp(t)
	a.statusMsg = "temporary"
	a.statusMsgExpiry = time.Now().Add(-time.Second)
	a.browseCenterIdx = 1
	a.Update(tickMsg(time.Now()))
	if a.statusMsg != "" {
		t.Fatalf("statusMsg = %q, want cleared after expiry", a.statusMsg)
	}
	if a.browseTicks != 1 {
		t.Fatalf("browseTicks = %d, want 1", a.browseTicks)
	}
	a.browseTicks = browseFadeOutTicks - 1
	a.Update(tickMsg(time.Now()))
	if !a.browseExpired {
		t.Fatal("browseExpired not set after fade-out ticks")
	}
}

func TestUpdateTrackDoneAdvancesQueue(t *testing.T) {
	a := updateApp(t)
	a.currentTrack = &a.tracks[0]
	a.ids = []string{a.tracks[1].ID}
	_, cmd := a.Update(trackDoneMsg{})
	if cmd == nil {
		t.Fatal("trackDoneMsg did not return an advance command")
	}
	if len(a.ids) != 0 {
		t.Fatalf("queue = %v, want drained", a.ids)
	}
}

func TestUpdateRetroChangedNilPlayerSafe(t *testing.T) {
	a := updateApp(t)
	a.Update(retroChangedMsg{idx: 3})
	if a.retroIdx != 3 {
		t.Fatalf("retroIdx = %d, want 3", a.retroIdx)
	}
}

func TestUpdateProgressAndViewportMessages(t *testing.T) {
	a := updateApp(t)
	if _, cmd := a.Update(struct{}{}); cmd != nil {
		t.Fatal("unknown message returned a command")
	}
}

func TestUpdateSearchOverlayForwardsNonText(t *testing.T) {
	a := updateApp(t)
	a.activeOvl = overlaySearch
	a.searchInput.Focus()
	a.searchInput.SetValue("blue")
	a.applyFilter()
	before := a.filteredLen()
	a.Update(struct{}{})
	if a.filteredLen() != before {
		t.Fatalf("non-search message changed filter: %d -> %d", before, a.filteredLen())
	}
}

func TestUpdateScanDoneWithStorePath(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	a := updateApp(t)
	a.st = st
	_, cmd := a.Update(scanDoneMsg{tracks: []library.Track{{ID: "t1", Path: "/m/a.mp3", Title: "A"}}})
	// A rescan reloads the favorites membership set (for the row marker);
	// no playlist list reload is triggered when none are shown.
	if cmd == nil {
		t.Fatal("scanDoneMsg did not reload the favorites set")
	}
	if _, ok := cmd().(favoritesSetLoadedMsg); !ok {
		t.Fatalf("scanDoneMsg returned unexpected command %T", cmd())
	}
}

func TestScanDoneRefreshesPlaylistViews(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()

	// Playlist track level: rescan returns both playlist list and track reloads.
	a := updateApp(t)
	a.st = st
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	a.playlists = []store.Playlist{{ID: "p1", Name: "One"}}
	_, cmd := a.Update(scanDoneMsg{tracks: []library.Track{{ID: "t1", Path: "/m/a.mp3", Title: "A"}}})
	if cmd == nil {
		t.Fatal("rescan at playlist track level did not return a refresh command")
	}

	// Playlist list level: rescan refreshes the playlist list counts.
	b := updateApp(t)
	b.st = st
	b.activeTab = tabPlaylist
	b.depth = playlistDepthList
	b.playlists = []store.Playlist{{ID: "p1", Name: "One"}}
	if _, cmd := b.Update(scanDoneMsg{tracks: []library.Track{{ID: "t1", Path: "/m/a.mp3", Title: "A"}}}); cmd == nil {
		t.Fatal("rescan at playlist list level did not return a refresh command")
	}

	// Local tab with no playlists loaded: only the favorites set reloads.
	c := updateApp(t)
	c.st = st
	c.activeTab = tabLocal
	if _, cmd := c.Update(scanDoneMsg{tracks: []library.Track{{ID: "t1", Path: "/m/a.mp3", Title: "A"}}}); cmd == nil {
		t.Fatal("rescan on Local tab did not reload the favorites set")
	} else if _, ok := cmd().(favoritesSetLoadedMsg); !ok {
		t.Fatalf("rescan on Local tab returned unexpected command %T", cmd())
	}
}

func TestScanDoneRefreshesOpenAddTracksPanel(t *testing.T) {
	a := updateApp(t)
	a.addingTracks = true
	a.addDelta = make(map[string]int)
	a.addInput.SetValue("")
	a.applyAddFilter()
	a.addCursor = len(a.addResults) - 1

	// Library shrinks: results must be rebuilt against the new slice and the
	// cursor clamped.
	a.Update(scanDoneMsg{tracks: []library.Track{
		{ID: "new", Path: "/music/new.mp3", Title: "New", Artist: "X"},
	}})
	if len(a.addResults) != 1 || a.addResults[0] != 0 {
		t.Fatalf("addResults = %v, want [0]", a.addResults)
	}
	if a.addCursor != 0 {
		t.Fatalf("addCursor = %d, want 0", a.addCursor)
	}

	// Toggling the only result must not panic and must target track 0.
	a.plTracks = nil
	cmd := a.handleAddTracksAction(actionAddTracksToggle, keyMsg(""))
	if cmd == nil {
		t.Fatal("toggle returned nil for visible result")
	}
	if a.addDelta["new"] != 1 {
		t.Fatalf("addDelta = %v, want new:+1", a.addDelta)
	}

	// Library grows: results reflect the query on the new slice.
	a.addInput.SetValue("beta")
	a.Update(scanDoneMsg{tracks: []library.Track{
		{ID: "1", Path: "/1.mp3", Title: "alpha"},
		{ID: "2", Path: "/2.mp3", Title: "beta"},
	}})
	if len(a.addResults) != 1 || a.addResults[0] != 1 {
		t.Fatalf("addResults = %v, want [1]", a.addResults)
	}
}

func TestAddTracksPanelIgnoresStaleIndices(t *testing.T) {
	a := updateApp(t)
	a.addingTracks = true
	a.addResults = []int{99}
	a.addCursor = 0
	a.W, a.H = 100, 30
	// Rendering must not panic on an out-of-range index.
	_ = a.renderPlaylistAddPanel(60, 20)
	// Toggling must also be a safe no-op.
	if cmd := a.handleAddTracksAction(actionAddTracksToggle, keyMsg("")); cmd != nil {
		t.Fatal("stale index produced an add command")
	}
}

func TestMediaStopClearsTrackAndLyricsState(t *testing.T) {
	a := updateApp(t)
	a.currentTrack = &a.tracks[0]
	a.isFavorite = true
	a.lines = []lyrics.Line{{Time: time.Second, Text: "line"}}
	a.synced = true
	a.activeIdx = 0
	a.prevActiveIdx = 0
	a.trackID = a.tracks[0].ID
	a.offset = 500 * time.Millisecond
	a.maxTextW = 10
	a.lyricsLoading = true
	a.browseCenterIdx = 0
	a.browseTicks = 3
	a.browseExpired = true

	a.globalAction(actionMediaStop, tea.KeyMsg{})
	if a.currentTrack != nil || a.isFavorite {
		t.Fatalf("currentTrack=%v isFavorite=%v, want cleared", a.currentTrack, a.isFavorite)
	}
	if a.lines != nil || a.synced || a.activeIdx != -1 || a.prevActiveIdx != -1 || a.trackID != "" ||
		a.offset != 0 || a.maxTextW != 0 || a.lyricsLoading || a.browseCenterIdx != -1 || a.browseTicks != 0 || a.browseExpired {
		t.Fatalf("lyrics state not fully cleared: %+v", a.LyricsState)
	}
	if a.mqTitle.text != "" {
		t.Fatalf("mqTitle = %q, want cleared", a.mqTitle.text)
	}
}

func TestPlaybackEndedAndRemovedTrackClearLyrics(t *testing.T) {
	start := func(t *testing.T) *App {
		a := updateApp(t)
		a.currentTrack = &a.tracks[0]
		a.lines = []lyrics.Line{{Time: time.Second, Text: "line"}}
		a.synced = true
		a.activeIdx = 0
		a.trackID = a.tracks[0].ID
		return a
	}

	b := start(t)
	b.Update(playbackEndedMsg{})
	if b.lines != nil || b.synced || b.activeIdx != -1 || b.trackID != "" {
		t.Fatalf("playbackEnded left lyrics state: %+v", b.LyricsState)
	}

	c := start(t)
	c.Update(scanDoneMsg{tracks: []library.Track{{ID: "other", Path: "/music/other.mp3", Title: "Other"}}})
	if c.currentTrack != nil || c.lines != nil || c.synced || c.activeIdx != -1 || c.trackID != "" || c.isFavorite {
		t.Fatalf("removed current track left state: %+v %+v", c.currentTrack, c.LyricsState)
	}
}

func TestStaleChipMessagesIgnoredAfterTrackChange(t *testing.T) {
	a := updateApp(t)
	tr := library.Track{ID: "t1", Path: "/music/a.mp3", Title: "A"}
	a.currentTrack = &tr
	a.chipBusy = true
	a.chipConverting = true
	gen := a.chipGen

	// Track changes via playResultMsg: chip state resets and generation bumps.
	next := library.Track{ID: "t2", Path: "/music/b.mp3", Title: "B"}
	a.Update(playResultMsg{track: &next})
	if a.chipGen == gen {
		t.Fatal("chipGen did not advance on track change")
	}
	if a.chipMode || a.chipBusy || a.chipConverting {
		t.Fatalf("chip state not reset: mode=%v busy=%v converting=%v", a.chipMode, a.chipBusy, a.chipConverting)
	}

	// The old track's successful conversion result must be ignored.
	a.Update(chip8DoneMsg{gen: gen, originPath: tr.Path, chipPath: "/tmp/old.mp3"})
	if a.chipPath != "" || a.chipOrigin != "" {
		t.Fatalf("stale chip result cached: %q/%q", a.chipPath, a.chipOrigin)
	}
	// The old track's failure must not overwrite the status or flags.
	a.chipBusy = false
	a.Update(chip8DoneMsg{gen: gen, err: errors.New("old failed")})
	if strings.Contains(a.statusMsg, "old failed") {
		t.Fatalf("stale chip error surfaced: %q", a.statusMsg)
	}
	// A stale crossfade completion must not turn on chip mode for the new track.
	a.Update(chipCrossfadeDoneMsg{gen: gen, chipMode: true})
	if a.chipMode {
		t.Fatal("stale crossfade enabled chipMode on the new track")
	}

	// A result for the current generation still works.
	a.chipBusy = true
	a.chipConverting = true
	a.Update(chip8DoneMsg{gen: a.chipGen, originPath: next.Path, chipPath: "/tmp/new.mp3"})
	if a.chipPath != "/tmp/new.mp3" || a.chipOrigin != next.Path {
		t.Fatalf("current chip result not cached: %q/%q", a.chipPath, a.chipOrigin)
	}
	if a.chipConverting || a.chipBusy {
		t.Fatalf("current result flags: busy=%v converting=%v", a.chipBusy, a.chipConverting)
	}
}

func TestStopEndAndRemovalResetChipState(t *testing.T) {
	newApp := func() *App {
		a := updateApp(t)
		a.currentTrack = &a.tracks[0]
		a.chipMode = true
		a.chipConverting = true
		return a
	}

	stop := newApp()
	gen := stop.chipGen
	stop.globalAction(actionMediaStop, tea.KeyMsg{})
	if stop.chipMode || stop.chipBusy || stop.chipConverting {
		t.Fatalf("media_stop left chip state: mode=%v busy=%v converting=%v", stop.chipMode, stop.chipBusy, stop.chipConverting)
	}
	if stop.chipGen == gen {
		t.Fatal("media_stop did not advance chipGen")
	}
	// A conversion finished for the stopped generation is ignored.
	stop.Update(chip8DoneMsg{gen: gen, originPath: "/music/a.mp3", chipPath: "/tmp/old.mp3"})
	if stop.chipPath != "" || stop.chipMode || stop.chipBusy {
		t.Fatalf("stale chip result leaked after stop: path=%q mode=%v busy=%v", stop.chipPath, stop.chipMode, stop.chipBusy)
	}

	ended := newApp()
	gen = ended.chipGen
	ended.Update(playbackEndedMsg{})
	if ended.chipMode || ended.chipConverting || ended.chipGen == gen {
		t.Fatalf("playbackEnded left chip state: mode=%v converting=%v gen=%d", ended.chipMode, ended.chipConverting, ended.chipGen)
	}

	removed := newApp()
	gen = removed.chipGen
	removed.Update(scanDoneMsg{tracks: []library.Track{{ID: "other", Path: "/music/other.mp3", Title: "Other"}}})
	if removed.chipMode || removed.chipConverting || removed.chipGen == gen {
		t.Fatalf("removed track left chip state: mode=%v converting=%v gen=%d", removed.chipMode, removed.chipConverting, removed.chipGen)
	}
}

func TestChipCrossfadeFailureReleasesBusyAndReportsError(t *testing.T) {
	a := updateApp(t)
	a.chipBusy = true
	a.chipMode = true
	a.Update(chipCrossfadeDoneMsg{gen: a.chipGen, chipMode: true, err: errors.New("open failed")})
	if a.chipBusy {
		t.Fatal("chipBusy not released after crossfade failure")
	}
	if !a.chipMode {
		t.Fatal("chipMode changed after a failed crossfade back")
	}
	if !strings.Contains(a.statusMsg, "open failed") {
		t.Fatalf("statusMsg = %q, want crossfade error", a.statusMsg)
	}
}

func TestScanDoneKeepsPlayingTrackHiddenByFilter(t *testing.T) {
	a := updateApp(t)
	a.tracks = []library.Track{
		{ID: "t1", Path: "/music/a.mp3", Title: "Alpha", Artist: "A", Album: "X"},
		{ID: "t2", Path: "/music/b.mp3", Title: "Beta", Artist: "B", Album: "Y"},
	}
	a.rebuildTrackPos()
	a.applyFilter()
	cur := a.tracks[0]
	a.currentTrack = &cur
	a.isFavorite = true
	a.lines = []lyrics.Line{{Time: time.Second, Text: "line"}}
	a.synced = true
	a.activeIdx = 0
	a.trackID = cur.ID

	// Hide the playing track with a search query.
	a.searchInput.SetValue("beta")
	a.applyFilter()
	if a.filteredPos(cur.ID) >= 0 {
		t.Fatal("test setup: current track should be filtered out")
	}

	a.Update(scanDoneMsg{tracks: []library.Track{
		{ID: "t1", Path: "/music/a.mp3", Title: "Alpha", Artist: "A", Album: "X"},
		{ID: "t2", Path: "/music/b.mp3", Title: "Beta", Artist: "B", Album: "Y"},
	}})
	if a.currentTrack == nil || a.currentTrack.ID != "t1" {
		t.Fatalf("currentTrack = %v, want kept hidden track", a.currentTrack)
	}
	if !a.isFavorite || a.lines == nil || a.trackID != "t1" {
		t.Fatalf("hidden track state cleared: fav=%v lines=%v trackID=%q", a.isFavorite, a.lines, a.trackID)
	}
	if a.statusMsg == T("track_removed") {
		t.Fatal("hidden-but-present track reported as removed")
	}
}

func TestScanProgressUpdatesStatusBar(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	a := updateApp(t)
	a.W, a.H = 100, 30
	a.loading = true

	a.Update(scanProgressMsg{done: 3, total: 10})
	if a.scanDone != 3 || a.scanTotal != 10 {
		t.Fatalf("scan progress = %d/%d, want 3/10", a.scanDone, a.scanTotal)
	}
	bar := auditANSI.ReplaceAllString(a.renderStatusBar(), "")
	if !strings.Contains(bar, "3/10") {
		t.Fatalf("status bar missing scan progress: %q", bar)
	}

	// Progress is ignored once loading finished.
	b := updateApp(t)
	b.loading = false
	b.Update(scanProgressMsg{done: 1, total: 2})
	if b.scanTotal != 0 {
		t.Fatalf("progress applied while not loading: %d/%d", b.scanDone, b.scanTotal)
	}

	// scanDoneMsg clears the counters and shows the result message.
	a.libScanFromReload = true
	a.Update(scanDoneMsg{tracks: a.tracks})
	if a.scanDone != 0 || a.scanTotal != 0 {
		t.Fatalf("scan counters not reset: %d/%d", a.scanDone, a.scanTotal)
	}
	if a.loading {
		t.Fatal("loading still true after scanDoneMsg")
	}
	bar = auditANSI.ReplaceAllString(a.renderStatusBar(), "")
	if strings.Contains(bar, "/10") {
		t.Fatalf("status bar still shows stale progress: %q", bar)
	}
}

func TestBlinkMsgReachesEveryTextInput(t *testing.T) {
	// A short blink interval keeps the real focus -> BlinkCmd -> BlinkMsg
	// chain intact while avoiding the default 530 ms wait per case.
	newFastInput := func() textinput.Model {
		ti := textinput.New()
		ti.Cursor.BlinkSpeed = time.Millisecond
		return ti
	}
	// Each case focuses the input through its real command chain, then feeds
	// the resulting cursor.BlinkMsg back through Update.  The input must
	// toggle its cursor visibility and return a follow-up blink command.
	cases := []struct {
		name  string
		build func(t *testing.T) *App
		focus func(a *App) tea.Cmd
		blink func(a *App) bool
	}{
		{
			name: "name",
			build: func(t *testing.T) *App {
				a := testApp()
				a.activeTab = tabPlaylist
				a.inputMode = playlistInputCreate
				a.nameInput = newFastInput()
				return a
			},
			focus: func(a *App) tea.Cmd { return a.nameInput.Focus() },
			blink: func(a *App) bool { return a.nameInput.Cursor.Blink },
		},
		{
			name: "add-tracks",
			build: func(t *testing.T) *App {
				a := testApp(library.Track{ID: "t1", Title: "one"})
				a.activeTab = tabPlaylist
				a.depth = playlistDepthTracks
				a.addingTracks = true
				a.addInput = newFastInput()
				return a
			},
			focus: func(a *App) tea.Cmd { return a.addInput.Focus() },
			blink: func(a *App) bool { return a.addInput.Cursor.Blink },
		},
		{
			name: "settings-edit",
			build: func(t *testing.T) *App {
				a := testApp()
				a.activeOvl = overlaySettings
				a.settingsEditing = true
				a.settingsActive = settingsFieldChipOpts
				a.settingsInput = newFastInput()
				return a
			},
			focus: func(a *App) tea.Cmd { return a.settingsInput.Focus() },
			blink: func(a *App) bool { return a.settingsInput.Cursor.Blink },
		},
		{
			name: "overlay-create",
			build: func(t *testing.T) *App {
				a := testApp()
				a.activeOvl = overlayAddToPlaylist
				a.overlayCreating = true
				a.nameInput = newFastInput()
				return a
			},
			focus: func(a *App) tea.Cmd { return a.nameInput.Focus() },
			blink: func(a *App) bool { return a.nameInput.Cursor.Blink },
		},
		{
			name: "search",
			build: func(t *testing.T) *App {
				a := testApp()
				a.activeOvl = overlaySearch
				a.searchInput = newFastInput()
				return a
			},
			focus: func(a *App) tea.Cmd { return a.searchInput.Focus() },
			blink: func(a *App) bool { return a.searchInput.Cursor.Blink },
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := tc.build(t)
			cmd := tc.focus(a)
			if cmd == nil {
				t.Fatal("focus returned nil command")
			}
			// Drive the first blink message produced by the focus command.
			msg := cmd()
			if _, ok := msg.(cursor.BlinkMsg); !ok {
				t.Fatalf("focus cmd produced %T, want cursor.BlinkMsg", msg)
			}
			_, follow := a.Update(msg)
			if follow == nil {
				t.Fatal("Update(cursor.BlinkMsg) returned nil follow-up command")
			}
			if !tc.blink(a) {
				t.Fatal("cursor did not toggle to visible after blink message")
			}
		})
	}

	// Without an active input scope the message is ignored safely.
	idle := testApp()
	if cmd := idle.blinkActiveInput(cursor.BlinkMsg{}); cmd != nil {
		t.Fatal("idle blinkActiveInput returned a command")
	}
}

func TestInputActionsStartCursorBlink(t *testing.T) {
	// Search action must return the Focus command so the cursor blinks
	// immediately.
	a := testApp()
	a.searchInput.Cursor.BlinkSpeed = time.Millisecond
	cmd, handled := a.globalAction(actionSearch, runeMsg("/"))
	if !handled {
		t.Fatal("library.search not handled")
	}
	if cmd == nil {
		t.Fatal("library.search returned nil command, cursor blink not started")
	}
	if _, ok := cmd().(cursor.BlinkMsg); !ok {
		t.Fatal("library.search focus cmd did not produce cursor.BlinkMsg")
	}

	// Entering settings edit mode must return the Focus command as well.
	for _, field := range []settingsField{settingsFieldMusicDir, settingsFieldChipOpts} {
		b := testApp()
		b.activeOvl = overlaySettings
		b.settingsActive = field
		b.musicDirInput = textinput.New()
		b.musicDirInput.Cursor.BlinkSpeed = time.Millisecond
		b.settingsInput = textinput.New()
		b.settingsInput.Cursor.BlinkSpeed = time.Millisecond
		cmd := b.settingsActivateField()
		if cmd == nil {
			t.Fatalf("settings field %v edit returned nil command, cursor blink not started", field)
		}
		msg := cmd()
		if _, ok := msg.(cursor.BlinkMsg); !ok {
			t.Fatalf("settings field %v focus cmd produced %T, want cursor.BlinkMsg", field, msg)
		}
	}

	// Playlist new-name input keeps returning a blink command.
	p := testApp()
	p.activeTab = tabPlaylist
	p.nameInput = textinput.New()
	p.nameInput.Cursor.BlinkSpeed = time.Millisecond
	if cmd := p.handlePlaylistListAction(actionPlaylistNew, runeMsg("N")); cmd == nil {
		t.Fatal("playlist.new returned nil command, cursor blink not started")
	}
}
