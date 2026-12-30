package tui

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestRowStyleAnsiStyledMatchesLipgloss(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })

	line := "  Kind of Blue · Miles Davis · Freddie FreeFLAC 09:45"
	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.ANSI256, termenv.ANSI, termenv.Ascii} {
		lipgloss.SetColorProfile(prof)
		checks := []struct {
			name string
			st   lipgloss.Style
			got  string
		}{
			{"default", styleTrackRowDefault, ansiStyled(line, subtext0, "", false)},
			{"selected", styleTrackRowSelected, ansiStyled(line, text, surface0, true)},
			{"playing", lipgloss.NewStyle().Bold(true), ansiStyled(line, "", "", true)},
			{"playingSelected", lipgloss.NewStyle().Background(lipgloss.Color(surface0)).Bold(true), ansiStyled(line, "", surface0, true)},
			{"modeIcon", lipgloss.NewStyle().Foreground(lipgloss.Color(mauve)).Bold(true), ansiStyled("▶", mauve, "", true)},
		}
		for _, c := range checks {
			want := c.st.Render(line)
			if c.name == "modeIcon" {
				want = c.st.Render("▶")
			}
			if c.got != want {
				t.Errorf("profile %s %s: got %q, want %q", prof.Name(), c.name, c.got, want)
			}
		}
	}
}
