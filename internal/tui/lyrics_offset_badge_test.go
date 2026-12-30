package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/lyrics"
)

func badgeTestApp() *App {
	a := testApp(
		library.Track{ID: "t1", Title: "Song", Artist: "Artist", Album: "Album", Path: "/m/1.mp3", FileFormat: "MP3", Duration: time.Minute},
	)
	a.W, a.H = 120, 30
	a.activeTab = tabLocal
	a.currentTrack = &a.tracks[0]
	a.lines = []lyrics.Line{{Time: time.Second, Text: "one"}, {Time: 2 * time.Second, Text: "two"}}
	a.synced = true
	a.activeIdx = 0
	return a
}

func TestFormatLyricsOffsetBadge(t *testing.T) {
	cases := map[time.Duration]string{
		0:                        "",
		500 * time.Millisecond:   "+0.5s",
		-1500 * time.Millisecond: "-1.5s",
		30 * time.Second:         "+30.0s",
	}
	for d, want := range cases {
		if got := formatLyricsOffsetBadge(d); got != want {
			t.Errorf("formatLyricsOffsetBadge(%v) = %q, want %q", d, got, want)
		}
	}
}

func TestLyricsOffsetBadgeVisibility(t *testing.T) {
	a := badgeTestApp()
	a.offset = 0
	if a.lyricsOffsetBadgeVisible() {
		t.Fatal("zero offset should hide badge")
	}
	a.offset = time.Second
	if !a.lyricsOffsetBadgeVisible() {
		t.Fatal("non-zero offset with synced lyrics should show badge")
	}
	a.synced = false
	if a.lyricsOffsetBadgeVisible() {
		t.Fatal("plain lyrics should hide badge")
	}
	a.synced = true
	a.currentTrack = nil
	if a.lyricsOffsetBadgeVisible() {
		t.Fatal("no current track should hide badge")
	}
}

func TestStatusBarShowsOffsetBadge(t *testing.T) {
	a := badgeTestApp()
	a.offset = 1500 * time.Millisecond
	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.ANSI256, termenv.ANSI, termenv.Ascii} {
		lipgloss.SetColorProfile(prof)
		bar := a.renderStatusBar()
		if !strings.Contains(auditANSI.ReplaceAllString(bar, ""), "+1.5s") {
			t.Errorf("%s: status bar missing offset badge: %q", prof.Name(), bar)
		}
		if got, want := bar, a.renderStatusBarQuantized(a.playbackDisplayState()); got != want {
			t.Errorf("%s: direct/quantized mismatch:\n got %q\nwant %q", prof.Name(), got, want)
		}
	}
	lipgloss.SetColorProfile(termenv.Ascii)
	a.offset = 0
	bar := a.renderStatusBar()
	if strings.Contains(bar, "+0") || strings.Contains(bar, "0.0s") {
		t.Fatalf("zero-offset status bar showed badge: %q", bar)
	}
}

func TestStatusBarOffsetBadgeFitsNarrow(t *testing.T) {
	a := badgeTestApp()
	a.offset = -2500 * time.Millisecond
	a.statusMsg = strings.Repeat("long status ", 10)
	a.framePlayback.state = 2 // playing
	for _, w := range []int{20, 40, 60, 80} {
		a.W = w
		bar := auditANSI.ReplaceAllString(a.renderStatusBar(), "")
		if got := strWidth(bar); got > w {
			t.Errorf("W=%d status bar width %d: %q", w, got, bar)
		}
	}
}

func TestOffsetAdjustUpdatesBadgeImmediately(t *testing.T) {
	a := badgeTestApp()
	a.framePlayback.state = 2
	a.handleKey(runeMsg("["))
	if a.offset != -500*time.Millisecond {
		t.Fatalf("offset after [ = %v", a.offset)
	}
	bar := auditANSI.ReplaceAllString(a.renderStatusBar(), "")
	if !strings.Contains(bar, "-0.5s") {
		t.Fatalf("status bar after offset earlier missing badge: %q", bar)
	}
	a.handleKey(runeMsg("]"))
	if a.offset != 0 {
		t.Fatalf("offset after ] = %v", a.offset)
	}
	bar = auditANSI.ReplaceAllString(a.renderStatusBar(), "")
	if strings.Contains(bar, "0.5s") {
		t.Fatalf("status bar after returning to zero still shows badge: %q", bar)
	}
}

func TestFullscreenLyricsHeaderShowsOffsetBadge(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	lipgloss.SetColorProfile(termenv.Ascii)
	a := badgeTestApp()
	a.currentView = viewFullscreen
	a.mqTitle = NewMarquee("", marqueeSep)
	a.mqArtist = NewMarquee("", marqueeSep)
	a.mqAlbum = NewMarquee("", marqueeSep)
	a.mqMeta = NewMarquee("", marqueeSep)
	a.mqTitle.SetText("Song")
	a.mqArtist.SetText("Artist")
	a.mqAlbum.SetText("Album")
	a.offset = 2 * time.Second
	out := a.renderFullLyrics()
	if !strings.Contains(auditANSI.ReplaceAllString(out, ""), "+2.0s") {
		t.Fatalf("fullscreen lyrics header missing offset badge:\n%s", out)
	}
	if strings.Contains(out, "\x1b[") {
		t.Fatal("Ascii fullscreen lyrics output contains SGR")
	}
	a.offset = 0
	out = a.renderFullLyrics()
	if strings.Contains(out, "+0.0s") {
		t.Fatalf("zero offset still shows badge:\n%s", out)
	}
}
