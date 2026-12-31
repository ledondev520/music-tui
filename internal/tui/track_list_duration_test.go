package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func trackDurationTestApp(tracks ...library.Track) *App {
	a := testApp(tracks...)
	a.W, a.H = 100, 20
	a.activeTab = tabLocal
	a.view = libraryViewTracks
	return a
}

func TestLocalHeaderShowsTotalDuration(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	a := trackDurationTestApp(
		library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One", Duration: time.Minute},
		library.Track{ID: "t2", Path: "/m/2.mp3", Title: "Two", Duration: 2 * time.Minute},
		library.Track{ID: "t3", Path: "/m/3.mp3", Title: "Three", Duration: 3 * time.Minute},
	)
	out := auditANSI.ReplaceAllString(a.View(), "")
	if !strings.Contains(out, "3 tracks · 06:00") {
		t.Fatalf("header missing total duration:\n%s", out)
	}
	SetLang(LangZH)
	out = auditANSI.ReplaceAllString(a.View(), "")
	if !strings.Contains(out, "3 首 · 06:00") {
		t.Fatalf("zh header missing total duration:\n%s", out)
	}
}

func TestPlaylistHeaderShowsTotalDurationHours(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	a := trackDurationTestApp()
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	a.playlists = []store.Playlist{{ID: "p", Name: "Long"}}
	a.plTracks = []library.Track{
		{ID: "t1", Path: "/m/1.mp3", Title: "One", Duration: time.Hour},
		{ID: "t2", Path: "/m/2.mp3", Title: "Two", Duration: 2*time.Minute + 3*time.Second},
	}
	out := auditANSI.ReplaceAllString(a.View(), "")
	if !strings.Contains(out, "2 tracks · 1:02:03") {
		t.Fatalf("playlist header missing hour total duration:\n%s", out)
	}
}

func TestHeaderDurationFollowsFilterAndSkipsZero(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	a := trackDurationTestApp(
		library.Track{ID: "t1", Path: "/m/1.mp3", Title: "Rainy Day", Duration: 2 * time.Minute},
		library.Track{ID: "t2", Path: "/m/2.mp3", Title: "Sunny Day", Duration: 3 * time.Minute},
		library.Track{ID: "t3", Path: "/m/3.mp3", Title: "Mystery", Duration: 0},
	)
	a.searchInput.SetValue("rainy")
	a.applyFilter()
	out := auditANSI.ReplaceAllString(a.View(), "")
	if !strings.Contains(out, "1 tracks · 02:00") {
		t.Fatalf("filtered header missing filtered duration:\n%s", out)
	}
	// All-zero durations: no suffix.
	b := trackDurationTestApp(library.Track{ID: "x", Path: "/m/x.mp3", Title: "Zero"})
	out = auditANSI.ReplaceAllString(b.View(), "")
	if strings.Contains(out, " · ") {
		t.Fatalf("zero-duration list shows duration suffix:\n%s", out)
	}
	// Empty list: no suffix.
	c := trackDurationTestApp()
	out = auditANSI.ReplaceAllString(c.View(), "")
	if strings.Contains(out, " · ") {
		t.Fatalf("empty list shows duration suffix:\n%s", out)
	}
	// Playlist filter also narrows the total.
	d := trackDurationTestApp()
	d.activeTab = tabPlaylist
	d.depth = playlistDepthTracks
	d.playlists = []store.Playlist{{ID: "p", Name: "Mix"}}
	d.plTracks = []library.Track{
		{ID: "t1", Path: "/m/1.mp3", Title: "Rainy Day", Duration: 2 * time.Minute},
		{ID: "t2", Path: "/m/2.mp3", Title: "Sunny Day", Duration: 3 * time.Minute},
	}
	d.searchInput.SetValue("sunny")
	d.applyPlaylistFilter()
	d.activeOvl = overlayNone
	out = auditANSI.ReplaceAllString(d.View(), "")
	if !strings.Contains(out, "1 tracks · 03:00") {
		t.Fatalf("playlist filtered header duration wrong:\n%s", out)
	}
}

func TestHeaderDurationNarrowWidthDoesNotOverflow(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	oldProf := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProf) })
	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.ANSI256, termenv.ANSI, termenv.Ascii} {
		lipgloss.SetColorProfile(prof)
		a := trackDurationTestApp(
			library.Track{ID: "t1", Path: "/m/1.mp3", Title: "A Very Long Title For Width Testing", Duration: 12*time.Minute + 34*time.Second},
			library.Track{ID: "t2", Path: "/m/2.mp3", Title: "Second Track", Duration: 5 * time.Minute},
		)
		a.W, a.H = 30, 12
		out := auditANSI.ReplaceAllString(a.View(), "")
		for _, line := range strings.Split(out, "\n") {
			if w := strWidth(line); w > a.W {
				t.Fatalf("profile %s line width %d > %d: %q", prof.Name(), w, a.W, line)
			}
		}
	}
}
