package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
)

// ── Recently played overlay ──────────────────────────────────────────────────

// recentLoadedMsg carries the recent-play history fetched from the store.
type recentLoadedMsg struct {
	tracks []library.Track
	times  []time.Time
	err    error
}

// cmdLoadRecent loads the recently-played history from the store.
func (a *App) cmdLoadRecent() tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return recentLoadedMsg{}
		}
		entries, err := a.st.RecentTrackEntries(0)
		if err != nil {
			return recentLoadedMsg{err: err}
		}
		tracks := make([]library.Track, len(entries))
		times := make([]time.Time, len(entries))
		for i := range entries {
			tracks[i] = entries[i].Track
			times[i] = entries[i].PlayedAt
		}
		return recentLoadedMsg{tracks: tracks, times: times}
	}
}

// cmdRecordPlay records a successful play in the store.  It is dispatched as
// a fire-and-forget command from Update so the database write happens off the
// UI goroutine.
func (a *App) cmdRecordPlay(trackID string) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil || trackID == "" {
			return noopMsg{}
		}
		_ = a.st.RecordPlay(trackID)
		return noopMsg{}
	}
}

// cmdRemovePlayHistory removes one track from the persisted play history.
func (a *App) cmdRemovePlayHistory(trackID string) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil || trackID == "" {
			return noopMsg{}
		}
		_ = a.st.RemovePlayHistory(trackID)
		return noopMsg{}
	}
}

// historyClearedMsg reports a completed ClearHistory write.
type historyClearedMsg struct{}

// cmdClearHistory clears the persisted play history.
func (a *App) cmdClearHistory() tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return historyClearedMsg{}
		}
		_ = a.st.ClearHistory()
		return historyClearedMsg{}
	}
}

// ── Recent overlay filter ────────────────────────────────────────────────────

// recentViewLen returns the number of rows shown in the recent overlay
// (filtered count while a filter is active).
func (a *App) recentViewLen() int {
	if a.rFiltered != nil {
		return len(a.rFiltered)
	}
	return len(a.recentTracks)
}

// recentIndexOf maps a displayed row position to the real index in
// recentTracks.  Returns -1 when pos is out of range.
func (a *App) recentIndexOf(pos int) int {
	if a.rFiltered != nil {
		if pos < 0 || pos >= len(a.rFiltered) {
			return -1
		}
		return a.rFiltered[pos]
	}
	if pos < 0 || pos >= len(a.recentTracks) {
		return -1
	}
	return pos
}

// recentTrackAt returns the track at displayed position pos.
func (a *App) recentTrackAt(pos int) library.Track {
	idx := a.recentIndexOf(pos)
	if idx < 0 {
		return library.Track{}
	}
	return a.recentTracks[idx]
}

// recentFilterVisible reports whether a recent-overlay filter is active.
func (a *App) recentFilterVisible() bool {
	return a.rQuery != ""
}

// recentSearchScope reports whether the shared search input currently drives
// the recent overlay filter.
func (a *App) recentSearchScope() bool {
	return a.activeOvl == overlayRecentSearch
}

// recentMatches reports whether the history track at real index idx matches
// the raw search query using the shared library search semantics (field
// prefixes and the default title / artist / album-artist / album match).
func (a *App) recentMatches(idx int, raw string) bool {
	if idx < 0 || idx >= len(a.recentTracks) {
		return false
	}
	return matchTrackQuery(a.recentTracks[idx], raw)
}

// applyRecentFilter rebuilds rFiltered from the shared search input.  When the
// query becomes empty the filter is cleared while the selected entry keeps its
// position in the full history.
func (a *App) applyRecentFilter() {
	raw := strings.TrimSpace(a.searchInput.Value())
	if raw == "" {
		if a.rFiltered == nil && a.rQuery == "" {
			return
		}
		keepIdx := -1
		if a.rFiltered != nil && a.recentCursor >= 0 && a.recentCursor < len(a.rFiltered) {
			keepIdx = a.rFiltered[a.recentCursor]
		}
		a.rFiltered = nil
		a.rQuery = ""
		if keepIdx >= 0 {
			a.recentCursor = keepIdx
		}
		a.clampRecentCursor()
		return
	}
	prevReal := -1
	if a.rFiltered != nil && a.recentCursor >= 0 && a.recentCursor < len(a.rFiltered) {
		prevReal = a.rFiltered[a.recentCursor]
	}
	idxs := make([]int, 0, len(a.recentTracks))
	for i := range a.recentTracks {
		if a.recentMatches(i, raw) {
			idxs = append(idxs, i)
		}
	}
	a.rFiltered = idxs
	a.rQuery = raw
	a.recentCursor = 0
	if prevReal >= 0 {
		for i, idx := range idxs {
			if idx == prevReal {
				a.recentCursor = i
				break
			}
		}
	}
	a.clampRecentCursor()
}

// refreshRecentFilter recomputes the active filter after the history changed.
func (a *App) refreshRecentFilter() {
	if a.rQuery == "" {
		a.clampRecentCursor()
		return
	}
	prevReal := -1
	if a.rFiltered != nil && a.recentCursor >= 0 && a.recentCursor < len(a.rFiltered) {
		prevReal = a.rFiltered[a.recentCursor]
	}
	idxs := make([]int, 0, len(a.recentTracks))
	for i := range a.recentTracks {
		if a.recentMatches(i, a.rQuery) {
			idxs = append(idxs, i)
		}
	}
	a.rFiltered = idxs
	a.recentCursor = 0
	if prevReal >= 0 {
		for i, idx := range idxs {
			if idx == prevReal {
				a.recentCursor = i
				break
			}
		}
	}
	a.clampRecentCursor()
}

// clearRecentFilter resets the recent overlay filter and the shared input.
// The cursor returns to the real history entry that was selected.
func (a *App) clearRecentFilter() {
	keepIdx := -1
	if a.rFiltered != nil && a.recentCursor >= 0 && a.recentCursor < len(a.rFiltered) {
		keepIdx = a.rFiltered[a.recentCursor]
	}
	a.rFiltered = nil
	a.rQuery = ""
	a.searchInput.SetValue("")
	a.searchInput.Blur()
	if keepIdx >= 0 {
		a.recentCursor = keepIdx
	}
	a.clampRecentCursor()
}

// clampRecentCursor keeps the recent-overlay cursor inside the displayed
// history range (filtered count while a search is active).
func (a *App) clampRecentCursor() {
	n := a.recentViewLen()
	if a.recentCursor >= n {
		a.recentCursor = n - 1
	}
	if a.recentCursor < 0 {
		a.recentCursor = 0
	}
}

// keepRecentCursorVisible scrolls the overlay body so the recent cursor stays
// inside the visible rows.
func (a *App) keepRecentCursorVisible() {
	a.scrollOverlayToCursor(a.recentCursor)
}

// handleRecentKey is the test-facing entry point for the recent overlay.
func (a *App) handleRecentKey(msg tea.KeyMsg) tea.Cmd {
	return a.runAction([]Scope{scopeOverlayRecent, scopeGlobal}, msg, a.handleRecentAction)
}

// handleRecentAction handles recent-overlay actions.
func (a *App) handleRecentAction(action ActionID, msg tea.KeyMsg) tea.Cmd {
	switch action {
	case actionReplayClose, actionCancel:
		a.closeOverlay()
	case actionClearFilter:
		a.clearRecentFilter()
		a.keepRecentCursorVisible()
	case actionNavDown:
		if a.recentCursor < a.recentViewLen()-1 {
			a.recentCursor++
			a.keepRecentCursorVisible()
		}
	case actionNavUp:
		if a.recentCursor > 0 {
			a.recentCursor--
			a.keepRecentCursorVisible()
		}
	case actionNavTop:
		a.recentCursor = 0
		a.keepRecentCursorVisible()
	case actionNavBottom:
		if n := a.recentViewLen(); n > 0 {
			a.recentCursor = n - 1
			a.keepRecentCursorVisible()
		}
	case actionNavPageDown:
		if n := a.recentViewLen(); n > 0 {
			a.recentCursor += a.overlayBodyAvail()
			if a.recentCursor >= n {
				a.recentCursor = n - 1
			}
			a.keepRecentCursorVisible()
		}
	case actionNavPageUp:
		if n := a.recentViewLen(); n > 0 {
			a.recentCursor -= a.overlayBodyAvail()
			if a.recentCursor < 0 {
				a.recentCursor = 0
			}
			a.keepRecentCursorVisible()
		}
	case actionReplayPlaySel:
		idx := a.recentIndexOf(a.recentCursor)
		if idx < 0 {
			return nil
		}
		t := a.recentTracks[idx]
		a.closeOverlay()
		return a.cmdPlayTrackByID(t.ID)
	case actionQueueAppend, actionQueueInsert:
		idx := a.recentIndexOf(a.recentCursor)
		if idx < 0 {
			return nil
		}
		t := a.recentTracks[idx]
		if a.findTrackByID(t.ID) == nil {
			return nil
		}
		a.enqueueTrackFeedback(t, action == actionQueueInsert)
	case actionReplayRemove:
		idx := a.recentIndexOf(a.recentCursor)
		if idx < 0 {
			return nil
		}
		t := a.recentTracks[idx]
		a.recentTracks = append(a.recentTracks[:idx], a.recentTracks[idx+1:]...)
		if idx < len(a.recentTimes) {
			a.recentTimes = append(a.recentTimes[:idx], a.recentTimes[idx+1:]...)
		}
		a.refreshRecentFilter()
		a.clampRecentCursor()
		a.keepRecentCursorVisible()
		a.statusMsg = fmt.Sprintf(T("recent_removed"), t.DisplayTitle())
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return a.cmdRemovePlayHistory(t.ID)
	case actionReplayClear:
		if len(a.recentTracks) == 0 {
			return nil
		}
		a.recentTracks = nil
		a.recentTimes = nil
		a.rFiltered = nil
		a.rQuery = ""
		a.searchInput.SetValue("")
		a.searchInput.Blur()
		a.recentCursor = 0
		a.ovlScrollRow = 0
		a.statusMsg = T("history_cleared")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return a.cmdClearHistory()
	}
	return nil
}

// recentCursorTrack returns the history track under the recent-overlay cursor
// when it still exists in the library, or nil.  Used by likeTarget for
// overlay-scoped favorite toggling.
func (a *App) recentCursorTrack() *library.Track {
	idx := a.recentIndexOf(a.recentCursor)
	if idx < 0 {
		return nil
	}
	t := a.recentTracks[idx]
	if a.findTrackByID(t.ID) == nil {
		return nil
	}
	return &t
}

// cmdLoadTrackStats fetches cumulative play statistics for trackID.
func (a *App) cmdLoadTrackStats(trackID string) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil || trackID == "" {
			return trackStatsLoadedMsg{trackID: trackID}
		}
		stats, err := a.st.TrackPlayStats(trackID)
		if err != nil {
			return trackStatsLoadedMsg{trackID: trackID}
		}
		return trackStatsLoadedMsg{trackID: trackID, stats: stats}
	}
}

// recordPlayCmd returns the command that records a successful play.  It is
// called from Update on playResultMsg; the track is ignored when the store is
// unavailable.
func (a *App) recordPlayCmd(track *library.Track) tea.Cmd {
	if track == nil || track.ID == "" {
		return nil
	}
	return a.cmdRecordPlay(track.ID)
}

// recentPlayedAt returns the stored latest play time for the recent overlay
// entry at index i, or the zero time when unknown.
func recentPlayedAt(a *App, i int) time.Time {
	if i < 0 || i >= len(a.recentTimes) {
		return time.Time{}
	}
	return a.recentTimes[i]
}

// formatRelativePlayedAt renders a lightweight relative timestamp for the
// recently-played list.  A zero time yields "" so callers omit the column.
func formatRelativePlayedAt(at, now time.Time, _ Lang) string {
	if at.IsZero() {
		return ""
	}
	d := now.Sub(at)
	if d < time.Minute {
		return T("relative_just_now")
	}
	if d < time.Hour {
		return fmt.Sprintf(T("relative_minutes_ago"), int(d/time.Minute))
	}
	if d < 24*time.Hour {
		return fmt.Sprintf(T("relative_hours_ago"), int(d/time.Hour))
	}
	if d < 48*time.Hour {
		return T("relative_yesterday")
	}
	if d < 7*24*time.Hour {
		return fmt.Sprintf(T("relative_days_ago"), int(d/(24*time.Hour)))
	}
	return at.Format("2006-01-02")
}
