package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/store"
)

func playlistListDurationApp(t *testing.T) *App {
	t.Helper()
	restoreLangIcons(t)
	SetLang(LangEN)
	a := testApp()
	a.W, a.H = 100, 20
	a.mqPlRow = NewMarquee("", marqueeSep)
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.playlists = []store.Playlist{
		{ID: store.FavoritesPlaylistID, Name: "Favorites", TrackCount: 3, TotalDuration: 12*time.Minute + 34*time.Second},
		{ID: "p2", Name: "Late Night", TrackCount: 2, TotalDuration: 45 * time.Minute},
		{ID: "p3", Name: "Empty", TrackCount: 0},
	}
	a.refreshPlListMaxColW()
	a.syncPlaylistRowMarquee()
	return a
}

func TestPlaylistListShowsDurationSuffix(t *testing.T) {
	a := playlistListDurationApp(t)
	out := auditANSI.ReplaceAllString(a.renderPlaylistListLevel(60, 10), "")
	if !strings.Contains(out, "3 tracks · 12:34") {
		t.Fatalf("favorites row missing duration:\n%s", out)
	}
	if !strings.Contains(out, "2 tracks · 45:00") {
		t.Fatalf("late night row missing duration:\n%s", out)
	}
	if !strings.Contains(out, "0 tracks") || strings.Contains(out, "0 tracks ·") {
		t.Fatalf("empty row should have count only:\n%s", out)
	}
	// Column width accounts for the suffix.
	want := strWidth("3 tracks · 12:34")
	if a.plListMaxColW < want {
		t.Fatalf("plListMaxColW = %d, want >= %d", a.plListMaxColW, want)
	}
}

func TestPlaylistListDurationHoursAndNarrowWidth(t *testing.T) {
	a := playlistListDurationApp(t)
	a.playlists = []store.Playlist{{ID: "p", Name: "Long", TrackCount: 4, TotalDuration: time.Hour + 2*time.Minute + 3*time.Second}}
	a.refreshPlListMaxColW()
	out := auditANSI.ReplaceAllString(a.renderPlaylistListLevel(50, 8), "")
	if !strings.Contains(out, "4 tracks · 1:02:03") {
		t.Fatalf("hour duration missing:\n%s", out)
	}
	oldProf := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProf) })
	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.ANSI256, termenv.ANSI, termenv.Ascii} {
		lipgloss.SetColorProfile(prof)
		a := playlistListDurationApp(t)
		out := auditANSI.ReplaceAllString(a.View(), "")
		for _, line := range strings.Split(out, "\n") {
			if w := strWidth(line); w > a.W {
				t.Fatalf("profile %s line width %d > %d: %q", prof.Name(), w, a.W, line)
			}
		}
	}
}

func TestPlaylistListDurationZeroTotalKeepsOldStyle(t *testing.T) {
	a := playlistListDurationApp(t)
	a.playlists = []store.Playlist{{ID: "p", Name: "Zero", TrackCount: 2}}
	a.refreshPlListMaxColW()
	out := auditANSI.ReplaceAllString(a.renderPlaylistListLevel(50, 8), "")
	if !strings.Contains(out, "2 tracks") || strings.Contains(out, "2 tracks ·") {
		t.Fatalf("zero-duration playlist shows suffix:\n%s", out)
	}
}
