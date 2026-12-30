package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestWriteCenteredTimePairMatchesCenterLines(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.Ascii, termenv.ANSI256, termenv.ANSI} {
		lipgloss.SetColorProfile(prof)
		for _, w := range []int{0, 1, 5, 10, 13, 34, 60} {
			for _, d := range [][2]time.Duration{
				{0, 0},
				{45 * time.Second, 3 * time.Minute},
				{59*time.Minute + 59*time.Second, 2 * time.Hour},
			} {
				var gotB strings.Builder
				writeCenteredTimePair(&gotB, d[0], d[1], w, overlay0)
				want := centerLines(formatTimePair(d[0], d[1]), w, overlay0, false)
				if got := gotB.String(); got != want {
					t.Fatalf("%s w=%d pos=%v dur=%v:\n got %q\nwant %q", prof.Name(), w, d[0], d[1], got, want)
				}
			}
		}
	}
}
