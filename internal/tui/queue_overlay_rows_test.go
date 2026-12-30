package tui

import (
	"fmt"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/library"
)

// legacyQueueRow builds the expected row with fmt.Sprintf + padRight +
// ansiStyled, using the intended `text` colour constant for the selected row.
func legacyQueueRow(i int, title, artist string, missing bool, cursor, innerW int) string {
	content := title + " · " + artist
	if missing {
		content = T("queue_missing_track")
	}
	row := fmt.Sprintf("%2d  %s", i+1, content)
	if i == cursor {
		return ansiStyled(padRight(row, innerW), text, surface0, true)
	}
	return ansiStyled(padRight(row, innerW), subtext0, "", false)
}

func TestQueueOverlayRowsMatchLegacyFormat(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() { SetLang(oldLang); setIconSet(oldIcons) })
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)

	tracks := []library.Track{
		{ID: "a", Title: "First", Artist: "Artist A"},
		{ID: "b", Title: "Second", Artist: "Artist B", Album: "Album"},
		{ID: "c", Title: "A Very Long Title That Will Overflow The Overlay Width For Sure", Artist: "Some Artist With A Long Name"},
	}
	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.ANSI256, termenv.ANSI, termenv.Ascii} {
		lipgloss.SetColorProfile(prof)
		a := &App{
			W: 80, H: 24,
			PlaybackState: PlaybackState{volume: 0.8},
			LyricsState:   LyricsState{activeIdx: -1, prevActiveIdx: -1, browseCenterIdx: -1},
		}
		a.tracks = tracks
		a.ids = []string{"a", "missing", "b", "c"}
		a.rebuildTrackPos()
		innerW := a.overlayInnerW(idealOverlayW, minOverlayW)
		for cursor := 0; cursor < len(a.ids); cursor++ {
			a.cursor = cursor
			got := a.renderQueueOverlay()
			// Reconstruct each row through the legacy helper and compare the
			// full overlay rendering in a fresh app.
			b := &App{
				W: a.W, H: a.H,
				PlaybackState: PlaybackState{volume: 0.8},
				LyricsState:   LyricsState{activeIdx: -1, prevActiveIdx: -1, browseCenterIdx: -1},
			}
			b.tracks = tracks
			b.ids = []string{"a", "missing", "b", "c"}
			b.cursor = cursor
			b.rebuildTrackPos()
			rows := make([]string, len(b.ids))
			for i, id := range b.ids {
				missing := true
				title, artist := "", ""
				if pos := b.trackPos(id); pos >= 0 {
					tr := b.tracks[pos]
					title, artist = tr.DisplayTitle(), displayArtist(tr)
					missing = false
				}
				rows[i] = legacyQueueRow(i, title, artist, missing, cursor, innerW)
			}
			div := dividerRow(innerW, overlay0)
			titleRows := []string{ansiStyled(iconWithSpace(iconQueue())+T("queue_title"), mauve, "", true), div}
			hintRows := []string{div, b.renderFooterChips(scopeOverlayQueue)}
			legacy := b.renderScrollableOverlay(titleRows, rows, hintRows, innerW)
			if got != legacy {
				t.Errorf("%s cursor=%d: overlay mismatch\n got %q\nwant %q", prof.Name(), cursor, got, legacy)
			}
		}
	}
}
