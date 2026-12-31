package tui

import (
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/lyrics"
)

func TestSyncLyricsActiveWithOffsetAndSnapBack(t *testing.T) {
	wav := writePCMTestWAV(t, 88200, 44100) // 2 seconds
	p := loadedTestPlayer(t, wav)
	a := &App{player: p}
	a.lines = []lyrics.Line{
		{Time: 0, Text: "one"},
		{Time: 500 * time.Millisecond, Text: "two"},
		{Time: 1500 * time.Millisecond, Text: "three"},
	}
	a.synced = true
	a.activeIdx = -1
	a.prevActiveIdx = -1

	// Seek to 600ms: line "two" is active.
	if err := p.Seek(600 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	a.syncLyricsActive()
	if a.activeIdx != 1 {
		t.Fatalf("activeIdx = %d, want 1", a.activeIdx)
	}
	if a.prevActiveIdx != -1 {
		t.Fatalf("prevActiveIdx = %d, want -1 before update", a.prevActiveIdx)
	}

	// Positive offset delays lyrics: at 600ms with +400ms offset the lyric
	// position is 200ms, so line "one" (index 0) is active.
	a.offset = 400 * time.Millisecond
	a.syncLyricsActive()
	if a.activeIdx != 0 {
		t.Fatalf("activeIdx with offset = %d, want 0", a.activeIdx)
	}
	a.offset = 0

	// Browse expired while playback sits on line "two": the first sync snaps
	// the cursor back to follow mode at the natural line boundary.
	a.browseCenterIdx = 2
	a.browseTicks = browseFadeOutTicks
	a.browseExpired = true
	a.activeIdx = 0 // previous tick highlighted "one"
	a.prevActiveIdx = 0
	a.syncLyricsActive()
	if a.browseCenterIdx != -1 || a.browseTicks != 0 || a.browseExpired {
		t.Fatalf("browse state after snap-back = center %d ticks %d expired %v", a.browseCenterIdx, a.browseTicks, a.browseExpired)
	}

	if a.activeIdx != 1 || a.prevActiveIdx != 0 {
		t.Fatalf("activeIdx/prevActiveIdx = %d/%d, want 1/0", a.activeIdx, a.prevActiveIdx)
	}
	// Same line again: browse state is left untouched even if marked expired.
	a.prevActiveIdx = a.activeIdx
	a.browseCenterIdx = 2
	a.browseExpired = true
	a.syncLyricsActive()
	if a.browseCenterIdx != 2 || !a.browseExpired {
		t.Fatalf("same-line sync cleared browse state: center %d expired %v", a.browseCenterIdx, a.browseExpired)
	}
}

func TestSyncLyricsActiveNoLinesOrUnsynced(t *testing.T) {
	a := &App{}
	a.activeIdx = 3
	a.syncLyricsActive()
	if a.activeIdx != -1 {
		t.Fatalf("empty lines activeIdx = %d, want -1", a.activeIdx)
	}
	a.lines = []lyrics.Line{{Time: 0, Text: "plain"}}
	a.synced = false
	a.activeIdx = 2
	a.syncLyricsActive()
	if a.activeIdx != -1 {
		t.Fatalf("unsynced activeIdx = %d, want -1", a.activeIdx)
	}
}
