package tui

import (
	"math/rand"

	"github.com/lonsty/music-tui/internal/library"
)

// ── Filter / index helpers ────────────────────────────────────────────────────

// filteredLen returns the number of tracks that pass the current filter.
func (a *App) filteredLen() int { return len(a.filteredIdxs) }

// filteredTrack returns the track at position pos in the filtered list.
// Returns a zero Track if pos is out of range.
func (a *App) filteredTrack(pos int) library.Track {
	if pos < 0 || pos >= len(a.filteredIdxs) {
		return library.Track{}
	}
	return a.tracks[a.filteredIdxs[pos]]
}

// filteredIdentity reports whether filteredIdxs is the identity table
// 0..n-1 (unfiltered view without a drilldown).
func (a *App) filteredIdentity() bool {
	if len(a.filteredIdxs) != len(a.tracks) {
		return false
	}
	for i, idx := range a.filteredIdxs {
		if idx != i {
			return false
		}
	}
	return true
}

// rebuildFilteredPos rebuilds the ID → filtered-position cache.  For the
// unfiltered identity view the filtered position equals the full-library
// position, so the existing trackPosByID cache is reused instead of building
// a second 10k-entry map on every applyFilter.
func (a *App) rebuildFilteredPos() {
	if a.filteredIdentity() {
		a.posByID = nil
		a.posByIdentity = true
	} else {
		a.posByIdentity = false
		if a.posByID == nil {
			a.posByID = make(map[string]int, len(a.filteredIdxs))
		} else {
			clear(a.posByID)
		}
		for pos, idx := range a.filteredIdxs {
			a.posByID[a.tracks[idx].ID] = pos
		}
	}
	// Filtering never changes the track set, so the cached right-column width
	// stays valid; only compute it when it has not been initialised yet
	// (e.g. an App constructed directly in tests). rebuildTrackPos recomputes
	// it whenever the track set changes.
	if a.trackRightColMaxW == 0 {
		a.rebuildTrackRightColW()
	}
}

// identityIndices returns the cached 0..len(tracks)-1 table used when no
// filter is active.  Callers must treat the result as read-only.
func (a *App) identityIndices() []int {
	n := len(a.tracks)
	if cap(a.identityIdxs) < n {
		a.identityIdxs = make([]int, n)
	} else {
		a.identityIdxs = a.identityIdxs[:n]
	}
	for i := range a.identityIdxs {
		a.identityIdxs[i] = i
	}
	return a.identityIdxs
}

// rebuildTrackPos rebuilds the ID → full-library-position cache used by queue
// and overlay lookups.  Call it whenever a.tracks is replaced.
func (a *App) rebuildTrackPos() {
	a.trackPosByID = make(map[string]int, len(a.tracks))
	for i := range a.tracks {
		a.trackPosByID[a.tracks[i].ID] = i
	}
	a.rebuildTrackRightColW()
	a.filteredTotalDurDirty = true
}

// rebuildTrackRightColW recomputes the cached right-column width from the
// full track set.
func (a *App) rebuildTrackRightColW() {
	maxW := trackRightColMinW
	for i := range a.tracks {
		if w := trackRightColWidth(&a.tracks[i]); w > maxW {
			maxW = w
		}
	}
	a.trackRightColMaxW = maxW
}

// trackRightColWidth returns the display width of trackRightColText(t)
// without allocating: "FORMAT mm:ss" is the format width, one space, and the
// mm:ss width (minutes are at least two digits, seconds exactly two).
func trackRightColWidth(t *library.Track) int {
	secs := int(t.Duration.Seconds())
	if secs < 0 {
		secs = 0
	}
	mins := secs / 60
	minsW := 2
	for m := mins; m >= 100; m /= 10 {
		minsW++
	}
	return strWidth(t.Format()) + 1 + minsW + 1 + 2
}

// trackRightColMinW is the minimum width of the format + duration column.
const trackRightColMinW = 10

// trackRightColText returns the right-column text for a track row.
func trackRightColText(t *library.Track) string {
	format := t.Format()
	var buf [64]byte
	n := len(format)
	copy(buf[:], format)
	buf[n] = ' '
	n++
	n = writeDuration(buf[:], n, t.Duration)
	return string(buf[:n])
}

// trackRightColW returns the width of the right format/duration column for a
// panel of innerW columns: at least trackRightColMinW, sized to the widest
// track when the library contains long durations, shrunk where necessary so
// the elastic middle column keeps at least 4 columns.
func (a *App) trackRightColW(innerW, leftFixW int) int {
	w := a.trackRightColMaxW
	if w < trackRightColMinW {
		w = trackRightColMinW
	}
	if maxW := innerW - leftFixW - 4; w > maxW {
		w = maxW
	}
	if w < 0 {
		w = 0
	}
	return w
}

// trackPos returns the position of id in a.tracks, or -1 when absent.
func (a *App) trackPos(id string) int {
	if len(a.trackPosByID) != len(a.tracks) {
		a.rebuildTrackPos()
	}
	if pos, ok := a.trackPosByID[id]; ok {
		return pos
	}
	return -1
}

// filteredPos returns the position of the track with the given ID in the
// filtered list, or -1 if it is not present.
func (a *App) filteredPos(id string) int {
	if a.posByIdentity {
		return a.trackPos(id)
	}
	if a.posByID != nil {
		if pos, ok := a.posByID[id]; ok {
			return pos
		}
		return -1
	}
	for i, idx := range a.filteredIdxs {
		if a.tracks[idx].ID == id {
			return i
		}
	}
	return -1
}

// cursorTrack returns the track currently under the cursor.
// Returns nil when the filtered list is empty.
func (a *App) cursorTrack() *library.Track {
	if len(a.filteredIdxs) == 0 {
		return nil
	}
	pos := a.cursorPos
	if pos < 0 {
		pos = 0
	}
	if pos >= len(a.filteredIdxs) {
		pos = len(a.filteredIdxs) - 1
	}
	t := a.tracks[a.filteredIdxs[pos]]
	return &t
}

// ── Shuffle helpers ───────────────────────────────────────────────────────────

// rebuildShuffleIDs creates a fresh shuffled ID order from the current
// filtered list.  IDs are stable across subsequent filter changes; the
// cmdPlayNext logic skips any ID no longer present in filteredIdxs.
func (a *App) rebuildShuffleIDs() {
	ids := make([]string, len(a.filteredIdxs))
	for i, idx := range a.filteredIdxs {
		ids[i] = a.tracks[idx].ID
	}
	rand.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
	a.shuffleIDs = ids
}
