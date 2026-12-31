package tui

import (
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func sumDurations(trs []library.Track) time.Duration {
	var d time.Duration
	for i := range trs {
		d += trs[i].Duration
	}
	return d
}

func TestLocalTotalDurationCacheFollowsFilter(t *testing.T) {
	a := testApp(
		library.Track{ID: "t1", Path: "/m/1.mp3", Title: "Rainy Day", Duration: 2 * time.Minute},
		library.Track{ID: "t2", Path: "/m/2.mp3", Title: "Sunny Day", Duration: 3 * time.Minute},
		library.Track{ID: "t3", Path: "/m/3.mp3", Title: "Rainy Night", Duration: 4 * time.Minute},
	)
	if got := a.localTotalDuration(); got != 9*time.Minute {
		t.Fatalf("initial total = %v, want 9m", got)
	}
	a.searchInput.SetValue("rainy")
	a.applyFilter()
	if got := a.localTotalDuration(); got != 6*time.Minute {
		t.Fatalf("filtered total = %v, want 6m", got)
	}
	// Cache hit returns the same value without recomputing.
	a.filteredTotalDur = 123 * time.Second
	a.filteredTotalDurDirty = false
	if got := a.localTotalDuration(); got != 123*time.Second {
		t.Fatalf("cached total = %v, want 123s", got)
	}
	// Invalidating recomputes from the filtered indices.
	a.filteredTotalDurDirty = true
	if got := a.localTotalDuration(); got != 6*time.Minute {
		t.Fatalf("recomputed total = %v, want 6m", got)
	}
	// Clearing the filter restores the full total.
	a.searchInput.SetValue("")
	a.applyFilter()
	if got := a.localTotalDuration(); got != 9*time.Minute {
		t.Fatalf("cleared total = %v, want 9m", got)
	}
	// Empty list / zero durations.
	b := testApp()
	if got := b.localTotalDuration(); got != 0 {
		t.Fatalf("empty total = %v, want 0", got)
	}
	c := testApp(library.Track{ID: "z", Path: "/m/z.mp3", Title: "Zero"})
	if got := c.localTotalDuration(); got != 0 {
		t.Fatalf("zero total = %v, want 0", got)
	}
}

func TestPlaylistTotalDurationCache(t *testing.T) {
	a := testApp()
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	a.playlists = []store.Playlist{{ID: "p", Name: "Mix"}}
	a.plTracks = []library.Track{
		{ID: "t1", Path: "/m/1.mp3", Title: "Rainy Day", Duration: 2 * time.Minute},
		{ID: "t2", Path: "/m/2.mp3", Title: "Sunny Day", Duration: 3 * time.Minute},
		{ID: "t3", Path: "/m/3.mp3", Title: "Rainy Night", Duration: 4 * time.Minute},
	}
	a.plTotalDurDirty = true
	if got := a.playlistTotalDuration(); got != 9*time.Minute {
		t.Fatalf("playlist total = %v, want 9m", got)
	}
	a.searchInput.SetValue("sunny")
	a.applyPlaylistFilter()
	if got := a.playlistTotalDuration(); got != 3*time.Minute {
		t.Fatalf("filtered playlist total = %v, want 3m", got)
	}
	a.clearPlaylistSearch(false)
	if got := a.playlistTotalDuration(); got != 9*time.Minute {
		t.Fatalf("cleared playlist total = %v, want 9m", got)
	}
	// Sorting and shuffling invalidate the cache.
	a.plSortOrder = 0
	a.handlePlaylistKey(runeMsg("o"))
	if got, want := a.playlistTotalDuration(), sumDurations(a.plTracks); got != want {
		t.Fatalf("sorted playlist total = %v, want %v", got, want)
	}
	// Empty playlist.
	a.plTracks = nil
	a.plTotalDurDirty = true
	if got := a.playlistTotalDuration(); got != 0 {
		t.Fatalf("empty playlist total = %v, want 0", got)
	}
}

func TestLocalTotalDurationAfterPlaylistPlayReplacement(t *testing.T) {
	a := testApp(
		library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One", Duration: 2 * time.Minute},
		library.Track{ID: "t2", Path: "/m/2.mp3", Title: "Two", Duration: 3 * time.Minute},
	)
	if got := a.localTotalDuration(); got != 5*time.Minute {
		t.Fatalf("initial total = %v, want 5m", got)
	}
	// Externally replacing filteredIdxs without applyFilter is covered by the
	// dirty flag set in rebuildTrackPos; simulate a playback replacement that
	// calls recalc.
	a.filteredIdxs = []int{1}
	a.recalcLocalTotalDur()
	if got := a.localTotalDuration(); got != 3*time.Minute {
		t.Fatalf("replaced total = %v, want 3m", got)
	}
}
