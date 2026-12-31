package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/lyrics"
)

func fullPanelTestApp(withTrack, withLyrics bool) *App {
	a := &App{
		W: 120, H: 30,
		currentView:   viewFullscreen,
		musicDir:      "/music",
		searchInput:   textinput.New(),
		progressBar:   progress.New(progress.WithoutPercentage()),
		mqTitle:       NewMarquee("Song title", marqueeSep),
		mqMeta:        NewMarquee("Artist · Album", marqueeSep),
		mqArtist:      NewMarquee("Artist", marqueeSep),
		mqAlbum:       NewMarquee("Album", marqueeSep),
		mqRow:         NewMarquee("", marqueeSep),
		PlaybackState: PlaybackState{volume: 0.8},
		LibraryState: LibraryState{tracks: []library.Track{
			{ID: "t1", Title: "Song title", Artist: "Artist", Album: "Album", FileFormat: "FLAC", Duration: 5 * time.Minute},
		}},
		LyricsState: LyricsState{activeIdx: -1, prevActiveIdx: -1, browseCenterIdx: -1},
	}
	if withTrack {
		a.currentTrack = &a.tracks[0]
	}
	if withLyrics {
		a.lines = make([]lyrics.Line, 20)
		for i := range a.lines {
			a.lines[i] = lyrics.Line{Time: time.Duration(i) * time.Second, Text: "Lyric line " + strings.Repeat("x", i)}
		}
		a.synced = true
		a.activeIdx = 5
	}
	a.framePlayback = playbackFrame{
		position: 90 * time.Second,
		duration: 5 * time.Minute,
	}
	a.syncMarquees()
	return a
}

// slowFullscreenFrame is the legacy fullscreen composition (per-panel
// renderPanelBorder text + joinHorizontalTop + blockLinesWidth) used as the
// byte-for-byte reference for the panel-block fast path.
func (a *App) slowFullscreenFrame() string {
	left := a.renderFullPlayer()
	body := left
	if a.fullLyricsVisible() {
		body = joinHorizontalTop(left, a.renderFullLyrics())
	}
	status := a.renderStatusBar()
	if topPad == 0 && blockLinesWidth(body, a.W) {
		if sw := strWidth(status); sw <= a.W && !strings.ContainsAny(status, "\n\t\r") {
			var sb strings.Builder
			sb.WriteString(body)
			sb.WriteByte('\n')
			sb.WriteString(status)
			if sw < a.W {
				writeSpaces(&sb, a.W-sw)
			}
			return sb.String()
		}
	}
	return strings.Repeat("\n", topPad) + joinVerticalLeft(body, status)
}

func TestFullscreenPanelBlockFrameMatchesLegacy(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.Ascii, termenv.ANSI256} {
		lipgloss.SetColorProfile(prof)
		for _, withTrack := range []bool{true, false} {
			for _, withLyrics := range []bool{true, false} {
				for _, dims := range [][2]int{{120, 30}, {160, 40}, {100, 24}, {80, 24}, {50, 20}} {
					mk := func() *App {
						a := fullPanelTestApp(withTrack, withLyrics)
						a.W, a.H = dims[0], dims[1]
						return a
					}
					want := mk().slowFullscreenFrame()
					a := mk()
					fast := a.renderFullscreen()
					if fast != want {
						t.Fatalf("profile=%s track=%v lyrics=%v %dx%d: frame mismatch\nfast %q\nwant %q", prof.Name(), withTrack, withLyrics, dims[0], dims[1], fast, want)
					}
					if a.frameWidthSafe {
						// A width-safe frame must already fit a.W columns on every row.
						for _, ln := range cleanLines(fast) {
							if w := strWidth(ln); w > dims[0] {
								t.Fatalf("width-safe frame row width %d > %d at %dx%d: %q", w, dims[0], dims[0], dims[1], ln)
							}
						}
					}
				}
			}
		}
	}
}

func TestFullscreenPanelBlocksWidths(t *testing.T) {
	a := fullPanelTestApp(true, true)
	a.W, a.H = 120, 30
	left := a.renderFullPlayerBlock()
	right := a.renderFullLyricsBlock()
	if !left.ok || !right.ok {
		t.Fatalf("expected direct panels, left=%v right=%v", left.ok, right.ok)
	}
	if left.width != a.fullPlayerInnerW()+2 {
		t.Fatalf("left width = %d, want %d", left.width, a.fullPlayerInnerW()+2)
	}
	if right.width != a.fullLyricsW()+2 {
		t.Fatalf("right width = %d, want %d", right.width, a.fullLyricsW()+2)
	}
	if left.width+right.width != a.W {
		t.Fatalf("panels total width %d != %d", left.width+right.width, a.W)
	}
	// Single-panel layout (narrow terminal) still reports a full-width block.
	a.W = 40
	left = a.renderFullPlayerBlock()
	if !left.ok || left.width != a.W {
		t.Fatalf("narrow left block ok=%v width=%d want %d", left.ok, left.width, a.W)
	}
}
