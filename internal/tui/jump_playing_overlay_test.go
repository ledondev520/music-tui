package tui

import (
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func jumpOverlayApp() *App {
	a := testApp(
		library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One", Artist: "A", FileFormat: "MP3"},
		library.Track{ID: "t2", Path: "/m/2.mp3", Title: "Two", Artist: "B", FileFormat: "MP3"},
		library.Track{ID: "t3", Path: "/m/3.mp3", Title: "Three", Artist: "C", FileFormat: "MP3"},
	)
	a.W, a.H = 100, 30
	a.ids = []string{"t1", "t2", "t3"}
	a.cursor = 0
	a.activeOvl = overlayQueue
	cur := a.tracks[2] // t3 playing
	a.currentTrack = &cur
	return a
}

func TestQueueOverlayJumpToPlaying(t *testing.T) {
	a := jumpOverlayApp()
	cmd := a.handleQueueKey(runeMsg("c"))
	if cmd != nil {
		t.Fatalf("c returned unexpected command")
	}
	if a.cursor != 2 {
		t.Fatalf("queue cursor after jump = %d, want 2", a.cursor)
	}
	if a.activeOvl != overlayQueue {
		t.Fatal("overlay closed by jump")
	}
}

func TestQueueOverlayJumpToPlayingUnderFilter(t *testing.T) {
	a := jumpOverlayApp()
	a.searchInput.SetValue("three")
	a.applyQueueFilter()
	if a.qFiltered == nil || a.queueViewLen() != 1 {
		t.Fatalf("setup filter view = %d", a.queueViewLen())
	}
	a.cursor = 0
	a.handleQueueKey(runeMsg("c"))
	if a.queueIDAt(a.cursor) != "t3" {
		t.Fatalf("cursor entry after filtered jump = %q, want t3", a.queueIDAt(a.cursor))
	}
}

func TestQueueOverlayJumpToPlayingNotInQueueOrStopped(t *testing.T) {
	a := jumpOverlayApp()
	// Track is in the library but not in the queue.
	other := library.Track{ID: "zzz", Path: "/m/z.mp3", Title: "Z"}
	a.currentTrack = &other
	a.cursor = 1
	a.handleQueueKey(runeMsg("c"))
	if a.cursor != 1 {
		t.Fatalf("cursor moved to %d for missing playing track", a.cursor)
	}
	if a.statusMsg != T("track_not_in_list") {
		t.Fatalf("status = %q, want track_not_in_list", a.statusMsg)
	}
	// No playing track.
	a.currentTrack = nil
	a.cursor = 1
	a.handleQueueKey(runeMsg("c"))
	if a.statusMsg != T("no_track_selected") {
		t.Fatalf("status = %q, want no_track_selected", a.statusMsg)
	}
}

func TestRecentOverlayJumpToPlaying(t *testing.T) {
	a := jumpOverlayApp()
	a.activeOvl = overlayRecent
	a.recentTracks = []library.Track{a.tracks[0], a.tracks[1], a.tracks[2]}
	a.recentTimes = []time.Time{time.Now(), time.Now().Add(-time.Hour), time.Now().Add(-2 * time.Hour)}
	a.recentCursor = 0
	a.handleRecentKey(runeMsg("c"))
	if a.recentCursor != 2 {
		t.Fatalf("recent cursor after jump = %d, want 2", a.recentCursor)
	}
	// Not present in history.
	a.recentCursor = 0
	other := library.Track{ID: "zzz", Path: "/m/z.mp3"}
	a.currentTrack = &other
	a.handleRecentKey(runeMsg("c"))
	if a.recentCursor != 0 || a.statusMsg != T("track_not_in_list") {
		t.Fatalf("cursor=%d status=%q, want unchanged + track_not_in_list", a.recentCursor, a.statusMsg)
	}
	// No playing track.
	a.currentTrack = nil
	a.handleRecentKey(runeMsg("c"))
	if a.statusMsg != T("no_track_selected") {
		t.Fatalf("status = %q, want no_track_selected", a.statusMsg)
	}
}

func TestTopPlayedOverlayJumpToPlaying(t *testing.T) {
	a := jumpOverlayApp()
	a.activeOvl = overlayTopPlayed
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	a.tpEntries = []store.PlayStatEntry{
		{Track: a.tracks[0], PlayCount: 5, LastPlayedAt: base},
		{Track: a.tracks[1], PlayCount: 3, LastPlayedAt: base},
		{Track: a.tracks[2], PlayCount: 9, LastPlayedAt: base},
	}
	a.tpCursor = 0
	a.handleTopPlayedKey(runeMsg("c"))
	if a.tpCursor != 2 {
		t.Fatalf("top-played cursor after jump = %d, want 2", a.tpCursor)
	}
	a.tpCursor = 0
	other := library.Track{ID: "zzz", Path: "/m/z.mp3"}
	a.currentTrack = &other
	a.handleTopPlayedKey(runeMsg("c"))
	if a.tpCursor != 0 || a.statusMsg != T("track_not_in_list") {
		t.Fatalf("cursor=%d status=%q", a.tpCursor, a.statusMsg)
	}
}

func TestOverlayJumpPlayingKeymap(t *testing.T) {
	for _, ovl := range []overlay{overlayQueue, overlayRecent, overlayTopPlayed} {
		a := jumpOverlayApp()
		a.activeOvl = ovl
		scopes := a.activeScopes()
		if got, ok := registry.Resolve(scopes, runeMsg("c"), a); !ok || got != actionJumpPlaying {
			t.Fatalf("overlay %v: c resolved to %q, want %s", ovl, got, actionJumpPlaying)
		}
	}
}
