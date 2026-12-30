package tui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
)

// findTrackByID returns a copy of the track with the given ID, or nil.
func (a *App) findTrackByID(id string) *library.Track {
	pos := a.trackPos(id)
	if pos < 0 {
		return nil
	}
	t := a.tracks[pos]
	return &t
}

func (a *App) queueHas(id string) bool {
	for _, qid := range a.ids {
		if qid == id {
			return true
		}
	}
	return false
}

// enqueue inserts id at the front (play next) or back of the queue.
// It returns false when the track is already queued.
func (a *App) enqueue(id string, front bool) bool {
	if a.queueHas(id) {
		return false
	}
	if front {
		// Insert in place: grow by one slot and shift the existing entries
		// right; avoids allocating a fresh []string{id} slice per call.
		a.ids = append(a.ids, "")
		copy(a.ids[1:], a.ids[:len(a.ids)-1])
		a.ids[0] = id
	} else {
		a.ids = append(a.ids, id)
	}
	return true
}

// enqueueCursor adds the track under the list cursor to the queue.
func (a *App) enqueueCursor(ctx TrackListContext, front bool) tea.Cmd {
	t := ctx.TrackAt(*ctx.CursorPos)
	if t.ID == "" {
		return nil
	}
	a.enqueueTrackFeedback(t, front)
	return nil
}

// enqueueTrackFeedback inserts track into the play queue (front for "play
// next", back otherwise) and shows the matching transient status message.
// Shared by track lists and the recently-played overlay so both give the same
// duplicate and success feedback.
func (a *App) enqueueTrackFeedback(t library.Track, front bool) {
	if t.ID == "" {
		return
	}
	if !a.enqueue(t.ID, front) {
		a.statusMsg = T("queue_duplicate")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return
	}
	if front {
		a.statusMsg = T("queue_added_next")
	} else {
		a.statusMsg = T("queue_added_back")
	}
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// popPlayableQueueID removes and returns the first queued track that still
// exists in the library.  Returns "" when the queue is exhausted.
func (a *App) popPlayableQueueID() string {
	for len(a.ids) > 0 {
		id := a.ids[0]
		a.ids = a.ids[1:]
		if cap(a.ids) > 64 && cap(a.ids) > 4*len(a.ids) {
			// Drop the oversized backing array so popped IDs are not kept
			// reachable through the original buffer.
			a.ids = append([]string(nil), a.ids...)
		}
		if a.findTrackByID(id) != nil {
			a.clampQueueCursor()
			return id
		}
	}
	a.clampQueueCursor()
	return ""
}

func (a *App) clampQueueCursor() {
	if a.cursor >= len(a.ids) {
		a.cursor = len(a.ids) - 1
	}
	if a.cursor < 0 {
		a.cursor = 0
	}
}

// handleQueueKey is the test-facing entry point for the queue overlay.
func (a *App) handleQueueKey(msg tea.KeyMsg) tea.Cmd {
	return a.runAction([]Scope{scopeOverlayQueue, scopeGlobal}, msg, a.handleQueueAction)
}

// handleQueueAction handles queue-overlay actions.
func (a *App) handleQueueAction(action ActionID, msg tea.KeyMsg) tea.Cmd {
	switch action {
	case actionQueueClose, actionCancel:
		a.closeOverlay()
	case actionNavDown:
		if a.cursor < len(a.ids)-1 {
			a.cursor++
			a.keepQueueCursorVisible()
		}
	case actionNavUp:
		if a.cursor > 0 {
			a.cursor--
			a.keepQueueCursorVisible()
		}
	case actionNavTop:
		a.cursor = 0
		a.keepQueueCursorVisible()
	case actionNavBottom:
		if len(a.ids) > 0 {
			a.cursor = len(a.ids) - 1
			a.keepQueueCursorVisible()
		}
	case actionNavPageDown:
		if len(a.ids) > 0 {
			a.cursor += a.overlayBodyAvail()
			if a.cursor >= len(a.ids) {
				a.cursor = len(a.ids) - 1
			}
			a.keepQueueCursorVisible()
		}
	case actionNavPageUp:
		if len(a.ids) > 0 {
			a.cursor -= a.overlayBodyAvail()
			if a.cursor < 0 {
				a.cursor = 0
			}
			a.keepQueueCursorVisible()
		}
	case actionQueueRemove:
		if len(a.ids) > 0 {
			a.clampQueueCursor()
			a.ids = append(a.ids[:a.cursor], a.ids[a.cursor+1:]...)
			a.clampQueueCursor()
			a.keepQueueCursorVisible()
		}
	case actionQueuePlaySel:
		return a.playSelectedQueueItem()
	case actionQueueMoveDown:
		a.moveQueueCursor(1)
	case actionQueueMoveUp:
		a.moveQueueCursor(-1)
	case actionQueueClear:
		a.ids = nil
		a.cursor = 0
		a.ovlScrollRow = 0
	}
	return nil
}

// keepQueueCursorVisible scrolls the overlay body so the queue cursor stays
// inside the visible rows.
func (a *App) keepQueueCursorVisible() {
	a.scrollOverlayToCursor(a.cursor)
}

// moveQueueCursor swaps the selected queue entry with its neighbour delta
// positions away and moves the cursor with it.  Boundary moves are no-ops.
func (a *App) moveQueueCursor(delta int) {
	next := a.cursor + delta
	if a.cursor < 0 || a.cursor >= len(a.ids) || next < 0 || next >= len(a.ids) {
		return
	}
	a.ids[a.cursor], a.ids[next] = a.ids[next], a.ids[a.cursor]
	a.cursor = next
	a.keepQueueCursorVisible()
}

// playSelectedQueueItem plays the queue entry under the cursor, removing it
// and every entry before it from the queue (the played track is consumed,
// matching normal queue advance).  A missing track leaves the queue untouched.
func (a *App) playSelectedQueueItem() tea.Cmd {
	if a.cursor < 0 || a.cursor >= len(a.ids) {
		return nil
	}
	id := a.ids[a.cursor]
	t := a.findTrackByID(id)
	if t == nil {
		a.statusMsg = T("queue_missing_track")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return nil
	}
	a.ids = a.ids[a.cursor+1:]
	a.clampQueueCursor()
	a.keepQueueCursorVisible()
	a.closeOverlay()
	return a.cmdPlayTrackByID(id)
}
