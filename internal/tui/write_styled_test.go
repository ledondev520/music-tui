package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestWriteStyledMatchesAnsiStyled(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	parts := []string{"  ", "Kind of Blue · Miles Davis", "  FLAC 05:30"}
	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.ANSI256, termenv.ANSI, termenv.Ascii} {
		lipgloss.SetColorProfile(prof)
		cases := []struct {
			fg, bg string
			bold   bool
		}{
			{"", "", false},
			{subtext0, "", false},
			{text, surface0, true},
			{"", surface0, true},
			{"", "", true},
		}
		for _, c := range cases {
			var b strings.Builder
			writeStyled(&b, c.fg, c.bg, c.bold, parts...)
			want := ansiStyled(strings.Join(parts, ""), c.fg, c.bg, c.bold)
			if b.String() != want {
				t.Errorf("%s %+v: got %q want %q", prof.Name(), c, b.String(), want)
			}
		}
	}
}

func TestDividerRowMatchesAnsiStyled(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.ANSI256, termenv.Ascii} {
		lipgloss.SetColorProfile(prof)
		for _, colour := range []string{surface1, overlay0} {
			for _, w := range []int{0, 1, 12} {
				want := ansiStyled(strings.Repeat("─", w), colour, "", false)
				if got := dividerRow(w, colour); got != want {
					t.Errorf("%s %s w=%d: got %q want %q", prof.Name(), colour, w, got, want)
				}
				if got := dividerRow(w, colour); got != want {
					t.Errorf("%s %s w=%d cached: got %q want %q", prof.Name(), colour, w, got, want)
				}
			}
		}
	}
}
