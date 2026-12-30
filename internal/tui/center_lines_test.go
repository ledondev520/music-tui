package tui

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestCenterLinesMatchesLipgloss(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })

	cases := []struct {
		s    string
		w    int
		fg   string
		bold bool
	}{
		{"abc", 20, "", false},
		{"abc", 20, subtext0, false},
		{"abc", 20, overlay0, false},
		{"abc", 20, overlay1, true},
		{"00:01", 20, overlay0, false},
		{"hello", 3, overlay1, false},
		{"a\nb", 10, overlay0, false},
		{"short\nlonger", 12, overlay0, false},
		{"", 10, overlay1, false},
		{"abc", 0, overlay0, false},
		{"\x1b[1;38;2;1;2;3mab\x1b[0m", 12, overlay0, false},
		{"abcdef", 5, "", false},
		{"──", 10, surface1, false},
		{"短", 5, overlay0, false},
		{"中文", 7, overlay1, true},
		{"a\tb", 10, overlay0, false},
	}
	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.Ascii, termenv.ANSI256} {
		lipgloss.SetColorProfile(prof)
		for _, tc := range cases {
			st := lipgloss.NewStyle().Align(lipgloss.Center)
			if tc.fg != "" {
				st = st.Foreground(lipgloss.Color(tc.fg))
			}
			if tc.bold {
				st = st.Bold(true)
			}
			if tc.w > 0 {
				st = st.Width(tc.w)
			}
			want := st.Render(tc.s)
			got := centerLines(tc.s, tc.w, tc.fg, tc.bold)
			if got != want {
				t.Errorf("profile %s: centerLines(%q,%d,%q,%v) = %q, want %q", prof.Name(), tc.s, tc.w, tc.fg, tc.bold, got, want)
			}
		}
	}
}
