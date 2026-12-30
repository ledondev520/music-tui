package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestSettingsRowLineMatchesLegacy(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.Ascii, termenv.ANSI256, termenv.ANSI} {
		lipgloss.SetColorProfile(prof)
		for _, line := range []string{"", "abc", "  Music Directory  /music"} {
			for _, w := range []int{1, 10, 30, 72} {
				var want string
				if prof == termenv.TrueColor && len(line) >= 0 && strWidth(line) <= w && !strings.ContainsAny(line, "\n\t\r") {
					// legacy form
					want = ansiStyled(line, "", surface0, false)
					if ww := strWidth(line); ww < w {
						want += ansiStyled(strings.Repeat(" ", w-ww), "", surface0, false)
					}
				} else {
					want = lipgloss.NewStyle().Background(lipgloss.Color(surface0)).Width(w).Render(line)
				}
				got := settingsRowLine(line, w)
				if got != want {
					t.Fatalf("%s line=%q w=%d:\n got %q\nwant %q", prof.Name(), line, w, got, want)
				}
			}
		}
	}
}
