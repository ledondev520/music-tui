package tui

import (
	"fmt"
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

// clampRecentCursor keeps the recent-overlay cursor inside the history range.
func (a *App) clampRecentCursor() {
	if a.recentCursor >= len(a.recentTracks) {
		a.recentCursor = len(a.recentTracks) - 1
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
	case actionNavDown:
		if a.recentCursor < len(a.recentTracks)-1 {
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
		if len(a.recentTracks) > 0 {
			a.recentCursor = len(a.recentTracks) - 1
			a.keepRecentCursorVisible()
		}
	case actionNavPageDown:
		if len(a.recentTracks) > 0 {
			a.recentCursor += a.overlayBodyAvail()
			if a.recentCursor >= len(a.recentTracks) {
				a.recentCursor = len(a.recentTracks) - 1
			}
			a.keepRecentCursorVisible()
		}
	case actionNavPageUp:
		if len(a.recentTracks) > 0 {
			a.recentCursor -= a.overlayBodyAvail()
			if a.recentCursor < 0 {
				a.recentCursor = 0
			}
			a.keepRecentCursorVisible()
		}
	case actionReplayPlaySel:
		if a.recentCursor < 0 || a.recentCursor >= len(a.recentTracks) {
			return nil
		}
		t := a.recentTracks[a.recentCursor]
		a.closeOverlay()
		return a.cmdPlayTrackByID(t.ID)
	case actionQueueAppend, actionQueueInsert:
		if a.recentCursor < 0 || a.recentCursor >= len(a.recentTracks) {
			return nil
		}
		t := a.recentTracks[a.recentCursor]
		if a.findTrackByID(t.ID) == nil {
			return nil
		}
		a.enqueueTrackFeedback(t, action == actionQueueInsert)
	case actionReplayClear:
		if len(a.recentTracks) == 0 {
			return nil
		}
		a.recentTracks = nil
		a.recentTimes = nil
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
	if a.recentCursor < 0 || a.recentCursor >= len(a.recentTracks) {
		return nil
	}
	t := a.recentTracks[a.recentCursor]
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
