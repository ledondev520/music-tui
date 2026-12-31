package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/textinput"
)

// TestNormalFrameFastPathPadsStatusRight checks that a frame with full-width
// tab bar and body plus a shorter status bar is emitted directly with the
// status right-padded to the terminal width and marked width-safe.
func TestNormalFrameFastPathPadsStatusRight(t *testing.T) {
	a := perfFrameApp()
	frame, safe := a.renderUnclippedWidthSafe()
	if !safe {
		t.Fatal("expected width-safe fast path for a full-width normal frame")
	}
	lines := strings.Split(frame, "\n")
	if len(lines) == 0 {
		t.Fatal("empty frame")
	}
	for i, ln := range lines {
		if w := strWidth(ln); w != a.W {
			t.Fatalf("line %d width = %d, want %d", i, w, a.W)
		}
	}
	// Rendering twice must be stable and match View.
	if got := a.View(); got != frame {
		t.Fatalf("View() differs from renderUnclippedWidthSafe:\n%q\n%q", got, frame)
	}
}

// perfFrameApp builds a 10k-track App in the normal view, matching the
// benchmark fixture, with a 120x40 terminal.
func perfFrameApp() *App {
	a := &App{
		musicDir:  "/music",
		W:         120,
		H:         40,
		activeTab: tabLocal,

		searchInput: textinput.New(),
		progressBar: progress.New(progress.WithoutPercentage()),

		mqTitle:  NewMarquee("", marqueeSep),
		mqMeta:   NewMarquee("", marqueeSep),
		mqArtist: NewMarquee("", marqueeSep),
		mqAlbum:  NewMarquee("", marqueeSep),
		mqRow:    NewMarquee("", marqueeSep),
		mqPlRow:  NewMarquee("", marqueeSep),

		PlaybackState: PlaybackState{volume: 0.8},
		LibraryState:  LibraryState{tracks: benchTracks10K(), formatPref: formatPrefAll},
		LyricsState:   LyricsState{activeIdx: -1, prevActiveIdx: -1, browseCenterIdx: -1},
	}
	a.applyFilter()
	a.cursorPos = 5000
	a.currentTrack = &a.tracks[0]
	a.syncMarquees()
	a.syncRowMarquee()
	return a
}
