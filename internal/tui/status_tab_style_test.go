package tui

import (
	"testing"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/library"
)

func TestStatusBarAndTabBarMatchQuantizedProfiles(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() { SetLang(oldLang); setIconSet(oldIcons) })
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)

	a := &App{
		musicDir:      "/music",
		W:             120,
		H:             40,
		activeTab:     tabLocal,
		searchInput:   textinput.New(),
		progressBar:   progress.New(progress.WithoutPercentage()),
		mqTitle:       NewMarquee("", marqueeSep),
		mqMeta:        NewMarquee("", marqueeSep),
		mqArtist:      NewMarquee("", marqueeSep),
		mqAlbum:       NewMarquee("", marqueeSep),
		mqRow:         NewMarquee("", marqueeSep),
		mqPlRow:       NewMarquee("", marqueeSep),
		PlaybackState: PlaybackState{volume: 0.8},
		LibraryState:  LibraryState{formatPref: formatPrefAll},
		LyricsState:   LyricsState{activeIdx: -1, prevActiveIdx: -1, browseCenterIdx: -1},
	}
	a.applyFilter()
	a.tracks = []library.Track{{ID: "t1", Path: "/music/01.flac", Title: "Song", Artist: "Artist", Album: "Album", FileFormat: "FLAC", Duration: 180e9}}
	a.rebuildTrackPos()
	a.applyFilter()
	a.currentTrack = &a.tracks[0]
	a.syncMarquees()

	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.ANSI256, termenv.ANSI, termenv.Ascii} {
		lipgloss.SetColorProfile(prof)
		got := a.renderStatusBar()
		want := a.renderStatusBarQuantized(a.playbackDisplayState())
		if got != want {
			t.Errorf("%s status: got %q want %q", prof.Name(), got, want)
		}
	}

	// Tab bar against the legacy lipgloss join implementation.
	legacyTab := func(a *App) string {
		type tabDef struct {
			id    tabID
			icon  string
			label string
		}
		tabs := []tabDef{
			{tabPlaylist, iconPlaylist(), T("tab_playlist")},
			{tabLocal, iconLibrary(), T("tab_local")},
		}
		const activeMark = "▌ "
		const inactiveMark = "  "
		var parts []string
		for _, t := range tabs {
			sep := ""
			if t.icon != "" {
				sep = " "
			}
			body := t.icon + sep + t.label
			if t.id == a.activeTab {
				mark := ansiStyled(activeMark, mauve, "", true)
				parts = append(parts, mark+ansiStyled(body, mauve, "", true)+ansiStyled(" ", mauve, "", true))
			} else {
				parts = append(parts, ansiStyled(inactiveMark+body+" ", overlay0, "", false))
			}
		}
		return padRight(joinHorizontalTop(parts...), a.W)
	}
	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.ANSI256, termenv.ANSI, termenv.Ascii} {
		lipgloss.SetColorProfile(prof)
		for _, tab := range []tabID{tabPlaylist, tabLocal} {
			for _, w := range []int{0, 10, 80, 120} {
				a.activeTab = tab
				a.W = w
				if got, want := a.renderTabBar(), legacyTab(a); got != want {
					t.Errorf("%s tab %v w=%d: got %q want %q", prof.Name(), tab, w, got, want)
				}
			}
		}
	}
}
