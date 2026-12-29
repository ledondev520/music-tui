package tui

import (
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

func nextTestApp(t *testing.T, n int) *App {
	t.Helper()
	tracks := make([]library.Track, n)
	ids := []string{"a", "b", "c", "d"}
	for i := range tracks {
		tracks[i] = library.Track{ID: ids[i], Title: ids[i], Path: "/music/" + ids[i] + ".mp3"}
	}
	return testApp(tracks...)
}

func hideCurrent(t *testing.T, a *App, currentID, query string) {
	t.Helper()
	a.searchInput.SetValue(query)
	a.applyFilter()
	for i := range a.tracks {
		if a.tracks[i].ID == currentID {
			tt := a.tracks[i]
			a.currentTrack = &tt
			return
		}
	}
	t.Fatalf("current track %q not found", currentID)
}

func TestNextTrackPosHiddenCurrentSequentialSingleItem(t *testing.T) {
	a := nextTestApp(t, 1)
	// Current track is not part of the one-item filtered list.
	a.currentTrack = &library.Track{ID: "other", Path: "/other.mp3"}
	pos, ended, ok := a.nextTrackPos()
	if !ok || ended || pos != 0 {
		t.Fatalf("nextTrackPos = (%d, %v, %v), want (0, false, true)", pos, ended, ok)
	}
}

func TestNextTrackPosHiddenCurrentModes(t *testing.T) {
	for _, mode := range []playMode{playModeSequential, playModeLoop, playModeSingle} {
		a := nextTestApp(t, 3)
		a.playMode = mode
		hideCurrent(t, a, "a", "b") // only "b" matches
		pos, ended, ok := a.nextTrackPos()
		if !ok || ended || pos != 0 {
			t.Errorf("mode %v: nextTrackPos = (%d, %v, %v), want (0, false, true)", mode, pos, ended, ok)
		}
	}
}

func TestNextTrackPosVisibleCurrent(t *testing.T) {
	a := nextTestApp(t, 3)
	a.playMode = playModeSequential
	a.currentTrack = &a.tracks[0]
	if pos, ended, ok := a.nextTrackPos(); !ok || ended || pos != 1 {
		t.Fatalf("sequential = (%d, %v, %v), want (1, false, true)", pos, ended, ok)
	}
	a.currentTrack = &a.tracks[2]
	if _, ended, ok := a.nextTrackPos(); !ok || !ended {
		t.Fatalf("sequential at end = (_, %v, %v), want ended", ended, ok)
	}
	a.playMode = playModeLoop
	if pos, ended, ok := a.nextTrackPos(); !ok || ended || pos != 0 {
		t.Fatalf("loop at end = (%d, %v, %v), want (0, false, true)", pos, ended, ok)
	}
}

func TestNextTrackPosRandomHiddenCurrentStartsAtShuffleHead(t *testing.T) {
	a := nextTestApp(t, 3)
	a.playMode = playModeRandom
	// Shuffle head is the hidden current track, so a naive +1 would skip the
	// second shuffle entry too; the unknown-current path must start at index 0
	// and skip only the hidden entry.
	a.shuffleIDs = []string{"a", "b", "c"}
	hideCurrent(t, a, "a", "b") // only "b" passes the filter

	pos, ended, ok := a.nextTrackPos()
	if !ok || ended {
		t.Fatalf("random = (_, %v, %v), want playable", ended, ok)
	}
	if a.filteredTrack(pos).ID != "b" {
		t.Fatalf("random picked %q, want b", a.filteredTrack(pos).ID)
	}
}

func TestNextTrackPosRandomSkipsUnknownCurrent(t *testing.T) {
	a := nextTestApp(t, 2)
	a.playMode = playModeRandom
	a.shuffleIDs = []string{"a", "b"}
	// Current track is not in the shuffle order at all.
	a.currentTrack = &library.Track{ID: "gone", Path: "/gone.mp3"}

	pos, ended, ok := a.nextTrackPos()
	if !ok || ended {
		t.Fatalf("random = (_, %v, %v), want playable", ended, ok)
	}
	if a.filteredTrack(pos).ID != "a" {
		t.Fatalf("random picked %q, want shuffle head a", a.filteredTrack(pos).ID)
	}
}

func TestNextTrackPosEmpty(t *testing.T) {
	a := &App{}
	if _, _, ok := a.nextTrackPos(); ok {
		t.Fatal("empty library should not be playable")
	}
}

func TestPlaybackEndedStillReturnedForVisibleLastTrack(t *testing.T) {
	a := nextTestApp(t, 1)
	a.playMode = playModeSequential
	a.currentTrack = &a.tracks[0]
	cmd := a.cmdPlayNext()
	if cmd == nil {
		t.Fatal("cmdPlayNext returned nil")
	}
	if _, ok := cmd().(playbackEndedMsg); !ok {
		t.Fatalf("cmdPlayNext = %T, want playbackEndedMsg", cmd())
	}
}
