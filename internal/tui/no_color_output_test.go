package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/lonsty/music-tui/internal/store"
	"github.com/muesli/termenv"
)

// TestNoColorGradientAndRulePlain verifies gradient text and gradient rules
// emit plain text when the colour profile is Ascii.
func TestNoColorGradientAndRulePlain(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	lipgloss.SetColorProfile(termenv.Ascii)

	if got := gradientText("Hello 世界", true, gradientColors...); got != "Hello 世界" {
		t.Errorf("gradientText = %q, want plain text", got)
	}
	if got := gradientTextBg("Hello", true, surface0, gradientColors...); got != "Hello" {
		t.Errorf("gradientTextBg = %q, want plain text", got)
	}
	var rule strings.Builder
	writeGradientRule(&rule, 10, lyricRuleStopsLeft[:])
	if got := rule.String(); got != strings.Repeat("─", 10) {
		t.Errorf("writeGradientRule = %q, want 10 plain rule runes", got)
	}
	var centered strings.Builder
	writeCenteredGradientText(&centered, "  Center  ", 12)
	if strings.Contains(centered.String(), "\x1b[") {
		t.Errorf("writeCenteredGradientText emitted escapes: %q", centered.String())
	}
	if got := strWidth(centered.String()); got != 12 {
		t.Errorf("writeCenteredGradientText width = %d, want 12", got)
	}
}

// TestNoColorCoverArtPlain verifies cover art keeps its layout without SGR in
// Ascii and that the cover cache does not serve a styled render after the
// profile changes.
func TestNoColorCoverArtPlain(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })

	data := testImageBytes(t, 8, 8, "png")
	lipgloss.SetColorProfile(termenv.TrueColor)
	styled := renderCoverArt(data, 20, 10)
	if !strings.Contains(styled, "\x1b[") {
		t.Fatal("TrueColor cover art should contain SGR")
	}

	lipgloss.SetColorProfile(termenv.Ascii)
	plain := renderCoverArt(data, 20, 10)
	if strings.Contains(plain, "\x1b[") {
		t.Errorf("Ascii cover art emitted escapes: %q", plain)
	}
	if got, want := len(strings.Split(plain, "\n")), len(strings.Split(styled, "\n")); got != want {
		t.Errorf("cover lines = %d, want %d", got, want)
	}
	for i, line := range strings.Split(plain, "\n") {
		if w := strWidth(line); w != 20 {
			t.Errorf("cover line %d width = %d, want 20", i, w)
		}
	}

	// The App cover cache must re-render when the colour profile changes.
	a := newGoldenApp(t)
	a.currentTrack = &a.tracks[0]
	a.currentTrack.CoverArt = data
	lipgloss.SetColorProfile(termenv.TrueColor)
	if got := a.getCoverArt(20, 10); !strings.Contains(got, "\x1b[") {
		t.Fatal("cached TrueColor cover missing SGR")
	}
	lipgloss.SetColorProfile(termenv.Ascii)
	if got := a.getCoverArt(20, 10); strings.Contains(got, "\x1b[") {
		t.Errorf("cached cover served styled render after switching to Ascii: %q", got)
	}
}

// TestNoColorViewsEmitPlainText renders the main views and overlays in the
// colourless Ascii profile and asserts no escape sequences are emitted.
func TestNoColorViewsEmitPlainText(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	lipgloss.SetColorProfile(termenv.Ascii)

	a := newGoldenApp(t)
	a.cursorPos = 1

	check := func(name string) {
		t.Helper()
		got := a.View()
		if strings.Contains(got, "\x1b[") {
			i := strings.Index(got, "\x1b[")
			t.Errorf("%s: contains escape sequence near %q", name, got[max(0, i-40):min(len(got), i+60)])
		}
	}

	check("local")
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.playlists = []store.Playlist{
		{ID: store.FavoritesPlaylistID, Name: "Favorites", TrackCount: 3},
		{ID: "p2", Name: "Late Night", TrackCount: 2},
	}
	a.plListMaxColW = 2
	check("playlist-list")
	a.depth = playlistDepthTracks
	a.plTracks = goldenTracks()[:3]
	a.trackCursor = 0
	check("playlist-tracks")
	a.activeTab = tabLocal
	a.view = libraryViewAlbums
	check("albums")
	a.view = libraryViewTracks
	a.currentView = viewFullscreen
	a.lines = goldenLyrics()
	a.activeIdx = 2
	a.synced = true
	check("fullscreen")
	a.currentView = viewNormal
	a.recentTracks = goldenTracks()[:3]
	for _, ovl := range []overlay{overlayHelp, overlayInfo, overlayQueue, overlayRecent, overlaySettings, overlayAddToPlaylist} {
		a.activeOvl = ovl
		check("overlay")
	}
	a.activeOvl = overlaySearch
	check("search")
}
