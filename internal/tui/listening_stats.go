package tui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/store"
)

// ── Listening statistics overlay ──────────────────────────────────────────────

// listeningStatsLoadedMsg carries the aggregated play-log statistics fetched
// from the store for the listening-statistics overlay.
type listeningStatsLoadedMsg struct {
	stats store.ListeningStats
	err   error
}

// cmdLoadListeningStats loads the aggregated play-log statistics from the store.
func (a *App) cmdLoadListeningStats() tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return listeningStatsLoadedMsg{}
		}
		stats, err := a.st.ListeningStats("", 0)
		if err != nil {
			return listeningStatsLoadedMsg{err: err}
		}
		return listeningStatsLoadedMsg{stats: stats}
	}
}

// openListeningStatsOverlay shows the listening-statistics overlay; the data
// is refreshed asynchronously by cmdLoadListeningStats.
func (a *App) openListeningStatsOverlay() {
	a.activeOvl = overlayListeningStats
	a.ovlScrollRow = 0
	a.lsCursor = 0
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
// "Top tracks" rows (3 summary lines, the "By day" heading, one row per day
// and the "Top tracks" heading).  It mirrors renderListeningStatsOverlay and
// is used to keep the selected top row visible in the scrollable viewport.
// An empty log renders no header rows.
func (a *App) listeningStatsHeaderRows() int {
	if a.lsStats.TotalPlays == 0 {
		return 0
	}
	return 3 + 1 + len(a.lsStats.Days) + 1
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
	return a.listeningStatsHeaderRows() + len(a.lsStats.TopTracks)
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
	}
	return nil
}
