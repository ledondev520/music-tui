package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// ── Listening statistics overlay ──────────────────────────────────────────────

// listeningStatsLoadedMsg carries the raw play-log rows and library tracks
// fetched from the store for the listening-statistics overlay.  The overlay
// aggregates them in memory so a search filter can re-aggregate without
// touching the database again.
type listeningStatsLoadedMsg struct {
	rows   []store.PlayHistoryEntry
	tracks []library.Track
	err    error
}

// cmdLoadListeningStats loads the play-log rows and library tracks from the
// store.
func (a *App) cmdLoadListeningStats() tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return listeningStatsLoadedMsg{}
		}
		rows, err := a.st.PlayLogRows()
		if err != nil {
			return listeningStatsLoadedMsg{err: err}
		}
		tracks, err := a.st.AllTracks()
		if err != nil {
			return listeningStatsLoadedMsg{err: err}
		}
		return listeningStatsLoadedMsg{rows: rows, tracks: tracks}
	}
}

// listeningStatsFilterVisible reports whether a listening-statistics filter is
// active.
func (a *App) listeningStatsFilterVisible() bool {
	return a.lsQuery != ""
}

// listeningStatsSearchScope reports whether the shared search input currently
// drives the listening-statistics filter.
func (a *App) listeningStatsSearchScope() bool {
	return a.activeOvl == overlayListeningStatsSearch
}

// windowPresets are the day windows cycled by the window keys of the recent,
// most-played and listening-statistics overlays; 0 means all time.
var windowPresets = []int{0, 1, 7, 30, 90, 365}

// cycleWindowPreset returns the preset after cur in windowPresets (cur not
// found starts again at the first preset).
func cycleWindowPreset(cur int) int {
	for i, d := range windowPresets {
		if d == cur {
			return windowPresets[(i+1)%len(windowPresets)]
		}
	}
	return windowPresets[0]
}

// listeningStatsNow returns the current time for the overlay's days window;
// tests override it.
var listeningStatsNow = time.Now

// listeningStatsVisibleRows returns the loaded play-log snapshot restricted
// to the active day window (lsDays).
func (a *App) listeningStatsVisibleRows() []store.PlayHistoryEntry {
	return store.FilterPlayLogDays(a.lsRows, listeningStatsNow(), a.lsDays)
}

// recomputeListeningStats re-aggregates the loaded play log for lsQuery and
// the active day window, then clamps the cursor to the top-track list.
func (a *App) recomputeListeningStats() {
	rows := a.listeningStatsVisibleRows()
	a.lsStats = store.AggregateListeningStats(rows, a.lsTracks, a.lsQuery, 0)
	a.clampListeningStatsCursor()
}

// cycleListeningStatsWindow advances lsDays through the window presets and
// recomputes the statistics; cursor and scroll reset to the top.
func (a *App) cycleListeningStatsWindow() {
	a.lsDays = cycleWindowPreset(a.lsDays)
	a.recomputeListeningStats()
	a.lsCursor = 0
	a.ovlScrollRow = 0
	a.keepListeningStatsCursorVisible()
}

// applyListeningStatsFilter rebuilds the aggregate from the shared search
// input.
func (a *App) applyListeningStatsFilter() {
	raw := strings.TrimSpace(a.searchInput.Value())
	if raw == a.lsQuery {
		return
	}
	a.lsQuery = raw
	a.recomputeListeningStats()
	a.lsCursor = 0
	a.ovlScrollRow = 0
	a.keepListeningStatsCursorVisible()
}

// clearListeningStatsFilter resets the filter and the shared search input.
func (a *App) clearListeningStatsFilter() {
	a.lsQuery = ""
	a.searchInput.SetValue("")
	a.searchInput.Blur()
	a.recomputeListeningStats()
	a.lsCursor = 0
	a.ovlScrollRow = 0
	a.keepListeningStatsCursorVisible()
}

// openListeningStatsOverlay shows the listening-statistics overlay; the data
// is refreshed asynchronously by cmdLoadListeningStats.
func (a *App) openListeningStatsOverlay() {
	a.activeOvl = overlayListeningStats
	a.ovlScrollRow = 0
	a.lsCursor = 0
	a.lsDays = 0
	a.undoPlayLog = nil
}

// listeningStatsTopLen returns the number of selectable top-track rows.
func (a *App) listeningStatsTopLen() int {
	return len(a.lsStats.TopTracks)
}

// listeningStatsTopAt returns the top-track row at pos, if in range.
func (a *App) listeningStatsTopAt(pos int) (store.ListeningStatsTopTrack, bool) {
	if pos < 0 || pos >= len(a.lsStats.TopTracks) {
		return store.ListeningStatsTopTrack{}, false
	}
	return a.lsStats.TopTracks[pos], true
}

// clampListeningStatsCursor keeps lsCursor inside the top-track range.
func (a *App) clampListeningStatsCursor() {
	n := a.listeningStatsTopLen()
	if a.lsCursor >= n {
		a.lsCursor = n - 1
	}
	if a.lsCursor < 0 {
		a.lsCursor = 0
	}
}

// listeningStatsHeaderRows returns the number of body rows rendered above the
// "Top tracks" rows (5 summary lines: total plays, total time, busiest day,
// current streak, longest streak; then the "By day" heading, one row per day
// and the "Top tracks" heading).  It mirrors renderListeningStatsOverlay and
// is used to keep the selected top row visible in the scrollable viewport.
// An empty log renders no header rows.
func (a *App) listeningStatsHeaderRows() int {
	if a.lsStats.TotalPlays == 0 {
		return 0
	}
	return 5 + 1 + len(a.lsStats.Days) + listeningStatsWeekdayRows(a.lsStats) + listeningStatsHourRows(a.lsStats) + 1
}

// listeningStatsWeekdayRows returns the body rows of the "By weekday"
// section: heading plus played weekday rows, or 0 when none played.
func listeningStatsWeekdayRows(stats store.ListeningStats) int {
	n := len(listeningStatsWeekdayEntries(stats))
	if n == 0 {
		return 0
	}
	return 1 + n
}

// listeningStatsHourRows returns the body rows of the "By hour" section:
// heading plus played hour rows, or 0 when none played.
func listeningStatsHourRows(stats store.ListeningStats) int {
	n := len(listeningStatsHourEntries(stats))
	if n == 0 {
		return 0
	}
	return 1 + n
}

// rows: the "Top artists" heading plus one row per ranked artist.
func (a *App) listeningStatsArtistRows() int {
	return listeningStatsSectionRows(len(a.lsStats.TopArtists))
}

// listeningStatsAlbumRows returns the body rows rendered after the artist
// rows: the "Top albums" heading plus one row per ranked album.
func (a *App) listeningStatsAlbumRows() int {
	return listeningStatsSectionRows(len(a.lsStats.TopAlbums))
}

// listeningStatsGenreRows returns the body rows rendered after the album
// rows: the "Top genres" heading plus one row per ranked genre.
func (a *App) listeningStatsGenreRows() int {
	return listeningStatsSectionRows(len(a.lsStats.TopGenres))
}

// listeningStatsSectionRows returns 1 heading row plus n entries, or 0 when
// the section is empty.
func listeningStatsSectionRows(n int) int {
	if n == 0 {
		return 0
	}
	return 1 + n
}

// keepListeningStatsCursorVisible scrolls the overlay body so the selected
// top-track row stays inside the visible window.
func (a *App) keepListeningStatsCursorVisible() {
	bodyAvail := a.overlayBodyAvail()
	if bodyAvail < 1 {
		bodyAvail = 1
	}
	topStart := a.listeningStatsHeaderRows()
	row := topStart + a.lsCursor
	if row < a.ovlScrollRow {
		a.ovlScrollRow = row
		return
	}
	if row >= a.ovlScrollRow+bodyAvail {
		a.ovlScrollRow = row - bodyAvail + 1
	}
	if maxOffset := a.listeningStatsTotalRows() - bodyAvail; a.ovlScrollRow > maxOffset {
		a.ovlScrollRow = maxOffset
	}
	if a.ovlScrollRow < 0 {
		a.ovlScrollRow = 0
	}
}

// listeningStatsTotalRows returns the logical body row count of the overlay.
func (a *App) listeningStatsTotalRows() int {
	if a.lsStats.TotalPlays == 0 {
		return 0
	}
	return a.listeningStatsHeaderRows() + len(a.lsStats.TopTracks) + a.listeningStatsArtistRows() + a.listeningStatsAlbumRows() + a.listeningStatsGenreRows()
}

// handleListeningStatsKey is the test-facing entry point for the overlay.
func (a *App) handleListeningStatsKey(msg tea.KeyMsg) tea.Cmd {
	return a.runAction([]Scope{scopeOverlayListeningStats, scopeGlobal}, msg, a.handleListeningStatsAction)
}

// handleListeningStatsAction handles listening-statistics overlay actions.
func (a *App) handleListeningStatsAction(action ActionID, msg tea.KeyMsg) tea.Cmd {
	switch action {
	case actionListeningStatsClose, actionCancel:
		a.closeOverlay()
	case actionClearFilter:
		a.clearListeningStatsFilter()
	case actionNavDown:
		if a.lsCursor < a.listeningStatsTopLen()-1 {
			a.lsCursor++
			a.keepListeningStatsCursorVisible()
		}
	case actionNavUp:
		if a.lsCursor > 0 {
			a.lsCursor--
			a.keepListeningStatsCursorVisible()
		}
	case actionNavTop:
		a.lsCursor = 0
		a.keepListeningStatsCursorVisible()
	case actionNavBottom:
		if n := a.listeningStatsTopLen(); n > 0 {
			a.lsCursor = n - 1
			a.keepListeningStatsCursorVisible()
		}
	case actionNavPageDown:
		a.scrollOverlay(a.overlayBodyAvail())
	case actionNavPageUp:
		a.scrollOverlay(-a.overlayBodyAvail())
	case actionListeningStatsPlaySel:
		tr, ok := a.listeningStatsTopAt(a.lsCursor)
		if !ok || a.findTrackByID(tr.ID) == nil {
			return nil
		}
		a.closeOverlay()
		return a.cmdPlayTrackByID(tr.ID)
	case actionListeningStatsQAppend, actionListeningStatsQInsert:
		tr, ok := a.listeningStatsTopAt(a.lsCursor)
		if !ok {
			return nil
		}
		track := a.findTrackByID(tr.ID)
		if track == nil {
			return nil
		}
		a.enqueueTrackFeedback(*track, action == actionListeningStatsQInsert)
	case actionListeningStatsExport:
		tracks := store.ListeningStatsTracks(a.listeningStatsVisibleRows(), a.lsTracks, a.lsQuery)
		return a.cmdExportTracks(T("listening_title"), tracks)
	case actionListeningStatsExportArtists:
		tracks := store.ListeningStatsArtistTracks(a.listeningStatsVisibleRows(), a.lsTracks, a.lsQuery)
		return a.cmdExportTracks(T("listening_artists_export_name"), tracks)
	case actionListeningStatsCycleWindow:
		a.cycleListeningStatsWindow()
	case actionListeningStatsClearPlayLog:
		return a.clearListeningStatsPlayLog()
	case actionListeningStatsUndoClear:
		return a.undoListeningStatsClear()
	case actionListeningStatsRemovePlayLog:
		return a.removeListeningStatsTrackPlayLog()
	case actionAddToPlaylist:
		tr, ok := a.listeningStatsTopAt(a.lsCursor)
		if !ok || a.findTrackByID(tr.ID) == nil {
			return nil
		}
		return a.openAddToPlaylistOverlay([]string{tr.ID})
	case actionJumpPlaying:
		a.jumpListeningStatsToPlaying()
	}
	return nil
}

// listeningStatsCursorTrack returns the library track under the overlay
// cursor when it still exists, or nil.  Used by likeTarget and infoTarget.
func (a *App) listeningStatsCursorTrack() *library.Track {
	tr, ok := a.listeningStatsTopAt(a.lsCursor)
	if !ok {
		return nil
	}
	return a.findTrackByID(tr.ID)
}

// jumpListeningStatsToPlaying moves the listening-statistics cursor to the
// top-track row of the currently playing track when it is listed.
func (a *App) jumpListeningStatsToPlaying() {
	if a.currentTrack == nil {
		a.statusMsg = T("no_track_selected")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return
	}
	id := a.currentTrack.ID
	for pos := 0; pos < a.listeningStatsTopLen(); pos++ {
		if a.lsStats.TopTracks[pos].ID == id {
			a.lsCursor = pos
			a.keepListeningStatsCursorVisible()
			return
		}
	}
	a.statusMsg = T("track_not_in_list")
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// listeningStatsPlayLogUndoWindow is how long a cleared play log can be undone.
const listeningStatsPlayLogUndoWindow = 5 * time.Second

// cmdClearPlayLog deletes every persisted play-log row.
func (a *App) cmdClearPlayLog() tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return noopMsg{}
		}
		_, _ = a.st.ClearPlayLog()
		return noopMsg{}
	}
}

// cmdRemovePlayLogTrack deletes every persisted play-log row of trackID.
func (a *App) cmdRemovePlayLogTrack(trackID string) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil || trackID == "" {
			return noopMsg{}
		}
		_, _ = a.st.RemovePlayLogTrack(trackID)
		return noopMsg{}
	}
}

// equalPlayLogRows reports whether two play-log snapshots hold the same rows
// in the same order with the same timestamps.
func equalPlayLogRows(a, b []store.PlayHistoryEntry) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].TrackID != b[i].TrackID || !a[i].PlayedAt.Equal(b[i].PlayedAt) {
			return false
		}
	}
	return true
}

// cmdRestorePlayLog writes rows back into the persisted play log.
func (a *App) cmdRestorePlayLog(rows []store.PlayHistoryEntry) tea.Cmd {
	copied := append([]store.PlayHistoryEntry(nil), rows...)
	return func() tea.Msg {
		if a.st == nil || len(copied) == 0 {
			return noopMsg{}
		}
		_ = a.st.RestorePlayLog(copied)
		return noopMsg{}
	}
}

// clearListeningStatsPlayLog snapshots the loaded play-log rows, empties the
// overlay snapshot and clears the persisted log.  It is a no-op when the log
// is already empty.
func (a *App) clearListeningStatsPlayLog() tea.Cmd {
	if len(a.lsRows) == 0 {
		return nil
	}
	before := append([]store.PlayHistoryEntry(nil), a.lsRows...)
	a.undoPlayLog = &undoPlayLog{
		kind:      undoPlayLogClear,
		before:    before,
		after:     nil,
		removed:   before,
		cursor:    a.lsCursor,
		scroll:    a.ovlScrollRow,
		expiresAt: time.Now().Add(listeningStatsPlayLogUndoWindow),
	}
	a.lsRows = nil
	a.recomputeListeningStats()
	a.lsCursor = 0
	a.ovlScrollRow = 0
	a.statusMsg = T("playlog_cleared")
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	return a.cmdClearPlayLog()
}

// undoListeningStatsClear restores the play log changed by the last clear
// (C) or per-track removal (x) within the undo window when the loaded rows
// still match the post-action snapshot; otherwise it reports undo expired.
func (a *App) undoListeningStatsClear() tea.Cmd {
	undo := a.undoPlayLog
	if undo == nil || time.Now().After(undo.expiresAt) || !equalPlayLogRows(a.lsRows, undo.after) {
		a.undoPlayLog = nil
		a.statusMsg = T("undo_expired")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return nil
	}
	a.undoPlayLog = nil
	a.lsRows = append([]store.PlayHistoryEntry(nil), undo.before...)
	a.recomputeListeningStats()
	a.lsCursor = undo.cursor
	a.clampListeningStatsCursor()
	a.ovlScrollRow = undo.scroll
	a.keepListeningStatsCursorVisible()
	a.statusMsg = fmt.Sprintf(T("playlog_restored"), len(undo.removed))
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	return a.cmdRestorePlayLog(undo.removed)
}

// removeListeningStatsTrackPlayLog deletes every loaded play-log row of the
// top track under the overlay cursor (and the persisted rows), re-aggregating
// the statistics and keeping a 5-second undo snapshot. It is a no-op when
// the track has no loaded rows.
func (a *App) removeListeningStatsTrackPlayLog() tea.Cmd {
	tr, ok := a.listeningStatsTopAt(a.lsCursor)
	if !ok {
		return nil
	}
	before := append([]store.PlayHistoryEntry(nil), a.lsRows...)
	after := make([]store.PlayHistoryEntry, 0, len(before))
	removed := make([]store.PlayHistoryEntry, 0, 2)
	for _, r := range before {
		if r.TrackID == tr.ID {
			removed = append(removed, r)
			continue
		}
		after = append(after, r)
	}
	if len(removed) == 0 {
		return nil
	}
	a.undoPlayLog = &undoPlayLog{
		kind:      undoPlayLogRemove,
		before:    before,
		after:     after,
		removed:   removed,
		cursor:    a.lsCursor,
		scroll:    a.ovlScrollRow,
		expiresAt: time.Now().Add(listeningStatsPlayLogUndoWindow),
	}
	a.lsRows = after
	a.recomputeListeningStats()
	a.clampListeningStatsCursor()
	a.keepListeningStatsCursorVisible()
	a.statusMsg = fmt.Sprintf(T("playlog_removed"), tr.Title, len(removed))
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	return a.cmdRemovePlayLogTrack(tr.ID)
}

// handleListeningStatsSearchAction routes actions resolved in the overlay's
// search input.
func (a *App) handleListeningStatsSearchAction(action ActionID, msg tea.KeyMsg) tea.Cmd {
	switch action {
	case actionSearchPlay:
		return a.handleListeningStatsAction(actionListeningStatsPlaySel, msg)
	case actionSearchCancel:
		a.activeOvl = overlayListeningStats
		a.clearListeningStatsFilter()
		return nil
	case actionQueueAppend, actionQueueInsert:
		return a.handleListeningStatsAction(action, msg)
	case actionListeningStatsExport, actionListeningStatsExportArtists, actionListeningStatsClearPlayLog, actionListeningStatsUndoClear, actionListeningStatsRemovePlayLog:
		return a.handleListeningStatsAction(action, msg)
	case actionNavDown:
		if a.lsCursor < a.listeningStatsTopLen()-1 {
			a.lsCursor++
			a.keepListeningStatsCursorVisible()
		}
		return nil
	case actionNavUp:
		if a.lsCursor > 0 {
			a.lsCursor--
			a.keepListeningStatsCursorVisible()
		}
		return nil
	case actionNavTop:
		a.lsCursor = 0
		a.keepListeningStatsCursorVisible()
		return nil
	case actionNavBottom:
		if n := a.listeningStatsTopLen(); n > 0 {
			a.lsCursor = n - 1
			a.keepListeningStatsCursorVisible()
		}
		return nil
	case actionNavPageDown:
		a.scrollOverlay(a.overlayBodyAvail())
		return nil
	case actionNavPageUp:
		a.scrollOverlay(-a.overlayBodyAvail())
		return nil
	}
	return a.forwardToInput(msg, []Scope{scopeInputSearch})
}
