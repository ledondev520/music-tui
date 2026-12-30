package tui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// Shared field comparators for the recent and top-played overlay sorts.
// Every comparator only compares the selected field; stable sorting keeps
// the pre-sort order (recent-first or play-count order) for equal keys.

func sortTitleCmp(a, b library.Track) int {
	la := strings.ToLower(library.SanitizeDisplayText(a.DisplayTitle()))
	lb := strings.ToLower(library.SanitizeDisplayText(b.DisplayTitle()))
	return strings.Compare(la, lb)
}

func sortArtistCmp(a, b library.Track) int {
	aa := a.Artist
	if aa == "" {
		aa = a.AlbumArtist
	}
	ab := b.Artist
	if ab == "" {
		ab = b.AlbumArtist
	}
	return strings.Compare(strings.ToLower(library.SanitizeDisplayText(aa)), strings.ToLower(library.SanitizeDisplayText(ab)))
}

func sortAlbumCmp(a, b library.Track) int {
	return strings.Compare(strings.ToLower(library.SanitizeDisplayText(a.Album)), strings.ToLower(library.SanitizeDisplayText(b.Album)))
}

func sortFormatCmp(a, b library.Track) int {
	return strings.Compare(a.Format(), b.Format())
}

func sortYearCmp(a, b library.Track) int {
	ya, yb := strings.TrimSpace(a.Year), strings.TrimSpace(b.Year)
	if ya == yb {
		return 0
	}
	if ya == "" {
		return 1
	}
	if yb == "" {
		return -1
	}
	return strings.Compare(ya, yb)
}

func sortDurationCmp(a, b library.Track) int {
	switch {
	case a.Duration < b.Duration:
		return -1
	case a.Duration > b.Duration:
		return 1
	}
	return 0
}

// recentSortLabel returns the localized label for a recent sort order.
func recentSortLabel(o recentSortOrder) string {
	switch o {
	case recentSortTitle:
		return T("sort_title")
	case recentSortArtist:
		return T("sort_artist")
	case recentSortAlbum:
		return T("sort_album")
	case recentSortFormat:
		return T("sort_format")
	case recentSortYear:
		return T("sort_year")
	case recentSortDuration:
		return T("sort_duration")
	default:
		return T("sort_recent_label")
	}
}

// topPlayedSortLabel returns the localized label for a top-played sort order.
func topPlayedSortLabel(o topPlayedSortOrder) string {
	switch o {
	case topPlayedSortTitle:
		return T("sort_title")
	case topPlayedSortArtist:
		return T("sort_artist")
	case topPlayedSortAlbum:
		return T("sort_album")
	case topPlayedSortFormat:
		return T("sort_format")
	case topPlayedSortYear:
		return T("sort_year")
	case topPlayedSortDuration:
		return T("sort_duration")
	default:
		return T("sort_play_count")
	}
}

// compareTracksByField returns the comparison for the given shared field
// selector: 0 = title, 1 = artist, 2 = album, 3 = format, 4 = year,
// 5 = duration.  Negative values mean "keep order" (no comparator).
func compareTracksByField(field int, a, b library.Track) int {
	switch field {
	case 0:
		return sortTitleCmp(a, b)
	case 1:
		return sortArtistCmp(a, b)
	case 2:
		return sortAlbumCmp(a, b)
	case 3:
		return sortFormatCmp(a, b)
	case 4:
		return sortYearCmp(a, b)
	case 5:
		return sortDurationCmp(a, b)
	}
	return 0
}

// applyRecentSort reorders recentTracks/recentTimes according to order while
// keeping the parallel slices aligned.  It preserves the selected track under
// the cursor and refreshes an active filter.
func (a *App) applyRecentSort(order recentSortOrder) {
	if order == recentSortRecent || recentSortFieldIndex(order) < 0 {
		// The stored history is always recent-first; callers only pass
		// non-default orders here.
		return
	}
	field := recentSortFieldIndex(order)
	n := len(a.recentTracks)
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	slices.SortStableFunc(idx, func(x, y int) int {
		return compareTracksByField(field, a.recentTracks[x], a.recentTracks[y])
	})
	tracks := make([]library.Track, n)
	times := make([]time.Time, len(a.recentTimes))
	if len(a.recentTimes) == n {
		for i, src := range idx {
			tracks[i] = a.recentTracks[src]
			times[i] = a.recentTimes[src]
		}
	} else {
		for i, src := range idx {
			tracks[i] = a.recentTracks[src]
		}
		times = a.recentTimes
	}
	// Remember the selected track ID and re-locate it after filtering.
	selectedID := ""
	if cur, ok := a.recentTrackAtCursor(); ok {
		selectedID = cur.ID
	}
	a.recentTracks = tracks
	a.recentTimes = times
	a.refreshRecentFilter()
	a.focusRecentTrackID(selectedID)
}

func recentSortFieldIndex(order recentSortOrder) int {
	switch order {
	case recentSortTitle:
		return 0
	case recentSortArtist:
		return 1
	case recentSortAlbum:
		return 2
	case recentSortFormat:
		return 3
	case recentSortYear:
		return 4
	case recentSortDuration:
		return 5
	}
	return -1
}

func topPlayedSortFieldIndex(order topPlayedSortOrder) int {
	switch order {
	case topPlayedSortTitle:
		return 0
	case topPlayedSortArtist:
		return 1
	case topPlayedSortAlbum:
		return 2
	case topPlayedSortFormat:
		return 3
	case topPlayedSortYear:
		return 4
	case topPlayedSortDuration:
		return 5
	}
	return -1
}

// recentTrackAtCursor returns the history track under the recent cursor.
func (a *App) recentTrackAtCursor() (library.Track, bool) {
	idx := a.recentIndexOf(a.recentCursor)
	if idx < 0 || idx >= len(a.recentTracks) {
		return library.Track{}, false
	}
	return a.recentTracks[idx], true
}

// focusRecentTrackID moves the recent cursor onto id in the displayed
// (possibly filtered) view, or clamps it when the track is gone.
func (a *App) focusRecentTrackID(id string) {
	if id == "" {
		a.clampRecentCursor()
		return
	}
	if a.rFiltered != nil {
		for pos, real := range a.rFiltered {
			if real >= 0 && real < len(a.recentTracks) && a.recentTracks[real].ID == id {
				a.recentCursor = pos
				return
			}
		}
	} else {
		for i := range a.recentTracks {
			if a.recentTracks[i].ID == id {
				a.recentCursor = i
				return
			}
		}
	}
	a.clampRecentCursor()
}

// applyTopPlayedSort reorders tpEntries according to order while keeping the
// selected track under the cursor and refreshing an active filter.
func (a *App) applyTopPlayedSort(order topPlayedSortOrder) {
	field := topPlayedSortFieldIndex(order)
	if field < 0 {
		return
	}
	selectedID := ""
	if cur, ok := a.topPlayedTrackAtCursor(); ok {
		selectedID = cur.ID
	}
	idx := make([]int, len(a.tpEntries))
	for i := range idx {
		idx[i] = i
	}
	slices.SortStableFunc(idx, func(x, y int) int {
		return compareTracksByField(field, a.tpEntries[x].Track, a.tpEntries[y].Track)
	})
	sorted := make([]store.PlayStatEntry, len(a.tpEntries))
	for i, src := range idx {
		sorted[i] = a.tpEntries[src]
	}
	a.tpEntries = sorted
	a.refreshTopPlayedFilter()
	a.focusTopPlayedTrackID(selectedID)
}

func (a *App) topPlayedTrackAtCursor() (library.Track, bool) {
	idx := a.topPlayedIndexOf(a.tpCursor)
	if idx < 0 || idx >= len(a.tpEntries) {
		return library.Track{}, false
	}
	return a.tpEntries[idx].Track, true
}

func (a *App) focusTopPlayedTrackID(id string) {
	if id == "" {
		a.clampTopPlayedCursor()
		return
	}
	if a.tpFiltered != nil {
		for pos, real := range a.tpFiltered {
			if real >= 0 && real < len(a.tpEntries) && a.tpEntries[real].Track.ID == id {
				a.tpCursor = pos
				return
			}
		}
	} else {
		for i := range a.tpEntries {
			if a.tpEntries[i].Track.ID == id {
				a.tpCursor = i
				return
			}
		}
	}
	a.clampTopPlayedCursor()
}

// handleRecentSort advances the recent overlay sort cycle and re-sorts.
func (a *App) handleRecentSort() {
	if len(a.recentTracks) == 0 {
		return
	}
	next := a.recentSort + 1
	if next >= recentSortOrderCount {
		next = recentSortRecent
	}
	a.recentSort = next
	a.applyRecentSort(next)
	a.keepRecentCursorVisible()
	a.statusMsg = fmt.Sprintf(T("sort_status"), recentSortLabel(next))
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// handleTopPlayedSort advances the top-played overlay sort cycle and re-sorts.
func (a *App) handleTopPlayedSort() {
	if len(a.tpEntries) == 0 {
		return
	}
	next := a.tpSort + 1
	if next >= topPlayedSortOrderCount {
		next = topPlayedSortCount
	}
	a.tpSort = next
	a.applyTopPlayedSort(next)
	a.keepTopPlayedCursorVisible()
	a.statusMsg = fmt.Sprintf(T("sort_status"), topPlayedSortLabel(next))
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// applyRecentSortDefault restores the stored recent-first order when the
// overlay closes after a custom sort (recentTracks/recentTimes are kept in
// recent-first order by every history operation).
func (a *App) applyRecentSortDefault() {
	// History slices are only ever reordered by applyRecentSort, which
	// rebuilds them from indices; the loaded order is the recent-first order
	// stored in recentLoadedOrder when it was last fetched.  Reloading from
	// the store on the next open (cmdLoadRecent) restores it authoritatively,
	// so only the in-memory slices need reordering when a reload is not
	// pending.  Re-sort by the parallel play times when available, keeping
	// entries without times at the end.
	n := len(a.recentTracks)
	if n < 2 {
		return
	}
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	if len(a.recentTimes) == n {
		slices.SortStableFunc(idx, func(x, y int) int {
			tx, ty := a.recentTimes[x], a.recentTimes[y]
			switch {
			case tx.IsZero() && ty.IsZero():
				return 0
			case tx.IsZero():
				return 1
			case ty.IsZero():
				return -1
			case tx.After(ty):
				return -1
			case ty.After(tx):
				return 1
			}
			return 0
		})
		tracks := make([]library.Track, n)
		times := make([]time.Time, n)
		for i, src := range idx {
			tracks[i] = a.recentTracks[src]
			times[i] = a.recentTimes[src]
		}
		a.recentTracks = tracks
		a.recentTimes = times
	}
	a.refreshRecentFilter()
	a.clampRecentCursor()
}

// applyTopPlayedSortDefault restores the default play-count order.
func (a *App) applyTopPlayedSortDefault() {
	n := len(a.tpEntries)
	if n < 2 {
		return
	}
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	slices.SortStableFunc(idx, func(x, y int) int {
		ex, ey := a.tpEntries[x], a.tpEntries[y]
		if ex.PlayCount != ey.PlayCount {
			if ex.PlayCount > ey.PlayCount {
				return -1
			}
			return 1
		}
		switch {
		case ex.LastPlayedAt.After(ey.LastPlayedAt):
			return -1
		case ey.LastPlayedAt.After(ex.LastPlayedAt):
			return 1
		}
		return 0
	})
	sorted := make([]store.PlayStatEntry, n)
	for i, src := range idx {
		sorted[i] = a.tpEntries[src]
	}
	a.tpEntries = sorted
	a.refreshTopPlayedFilter()
	a.clampTopPlayedCursor()
}
