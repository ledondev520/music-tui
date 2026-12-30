package tui

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestRenderOverlayBoxMatchesStyle(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })

	rowSets := [][]string{
		{"title", "abc"},
		{"title", "abc", "", "def"},
		{"a", "abcd"},
		{"\x1b[38;2;1;2;3mx\x1b[0m", "plain"},
		{"中文", "abc"},
		{"", ""},
		{},
	}
	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.ANSI256, termenv.ANSI, termenv.Ascii} {
		lipgloss.SetColorProfile(prof)
		for _, rows := range rowSets {
			w := 8
			for _, r := range rows {
				if rw := strWidth(r); rw > w {
					w = rw
				}
			}
			want := styleOverlayBox.Render(joinVerticalLeft(rows...))
			got := renderOverlayBox(rows, w)
			if got != want {
				t.Errorf("profile %s rows %q: renderOverlayBox mismatch\n got %q\nwant %q", prof.Name(), rows, got, want)
			}
		}
	}
}
