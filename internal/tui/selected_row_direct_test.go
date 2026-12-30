package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/library"
)

func TestWriteSelectedMarqueeRowMatchesLegacy(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })

	tracks := []library.Track{
		{ID: "t1", Title: "Song", Artist: "Artist", Album: "Album", FileFormat: "FLAC", Duration: 3 * time.Minute},
		{ID: "t2", Title: "A very long title that overflows the middle column", Artist: "Someone", Album: "Record", FileFormat: "MP3", Duration: 4 * time.Minute},
		{ID: "t3", Title: "中文标题", Artist: "艺术家", Album: "专辑", FileFormat: "MP3", Duration: 200 * time.Second},
	}
	profiles := []termenv.Profile{termenv.TrueColor, termenv.Ascii, termenv.ANSI256, termenv.ANSI}
	for _, prof := range profiles {
		lipgloss.SetColorProfile(prof)
		for _, tr := range tracks {
			for _, midW := range []int{4, 10, 20, 40} {
				for _, rightW := range []int{0, 4, 10, 14} {
					m := NewMarquee(rowMidText(tr), marqueeSep)
					icon := "  "
					var legacy strings.Builder
					writeStyled(&legacy, text, surface0, true, icon, m.Render(midW), fitWidthLeft(trackRightColText(&tr), rightW))
					want := legacy.String()
					var gotB strings.Builder
					if writeSelectedMarqueeRow(&gotB, icon, m, tr, midW, rightW, text, surface0, true) {
						if got := gotB.String(); got != want {
							t.Fatalf("%s track=%s midW=%d rightW=%d:\n got %q\nwant %q", prof.Name(), tr.ID, midW, rightW, got, want)
						}
					} else if prof == termenv.TrueColor || prof == termenv.Ascii {
						if m.textW <= midW && !strings.ContainsAny(m.text, "\t\r") {
							t.Fatalf("%s unexpectedly took fallback for midW=%d", prof.Name(), midW)
						}
					}
				}
			}
		}
	}
}
