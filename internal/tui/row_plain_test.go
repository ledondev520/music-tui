package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/library"
)

func TestWriteRowPlainMatchesFitHelpers(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })

	tracks := []library.Track{
		{Path: "/a.flac", Title: "Blue in Green", Artist: "Miles Davis", Album: "Kind of Blue", FileFormat: "FLAC", Duration: 330e9},
		{Path: "/b.mp3", Title: "A Very Long Title That Will Definitely Overflow The Middle Column Width", Artist: "Some Artist", Album: "Some Album", FileFormat: "MP3", Duration: 9*60*1e9 + 45e9},
		{Path: "/c.wav", Title: "No Album", FileFormat: "WAV", Duration: 0},
		{Path: "/d.ogg", Title: "Only Album", Album: "Solo", FileFormat: "OGG", Duration: 100 * 60 * 1e9},
		{Path: "/e.flac", Title: "Tiny", Artist: "A", Album: "B", FileFormat: "FLAC", Duration: 1e9},
	}
	prefixes := []string{"  ", "▶ "}
	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.ANSI256, termenv.ANSI, termenv.Ascii} {
		lipgloss.SetColorProfile(prof)
		for _, t2 := range tracks {
			for _, prefix := range prefixes {
				for _, midW := range []int{0, 1, 10, 40} {
					for _, rightW := range []int{0, 1, 10, 12} {
						for _, style := range []struct {
							fg, bg string
							bold   bool
						}{{subtext0, "", false}, {text, surface0, true}, {"", surface0, true}} {
							want := ansiStyled(prefix+fitWidth(rowMidText(t2), midW)+fitWidthLeft(trackRightColText(&t2), rightW), style.fg, style.bg, style.bold)
							var b strings.Builder
							writeRowPlain(&b, prefix, t2, midW, rightW, style.fg, style.bg, style.bold)
							if b.String() != want {
								t.Errorf("%s %q mid=%d right=%d style=%+v: got %q want %q",
									prof.Name(), t2.Path, midW, rightW, style, b.String(), want)
							}
						}
					}
				}
			}
		}
	}
}
