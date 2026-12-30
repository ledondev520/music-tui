package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestWriteLyricLineCenteredMatchesCenterLines(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.Ascii, termenv.ANSI256, termenv.ANSI} {
		lipgloss.SetColorProfile(prof)
		for _, text := range []string{"", "Intro", "一生所爱 · 卢冠廷", "a longer lyric line example"} {
			for _, w := range []int{0, 5, 16, 30, 40} {
				for _, dist := range []int{0, 1, 3, 6, 9} {
					colour, bold := lyricColourForDistance(dist, false)
					want := centerLines(text, w, colour, bold)
					var sb strings.Builder
					writeLyricLineCentered(&sb, text, w, dist, false)
					if got := sb.String(); got != want {
						t.Fatalf("%s text=%q w=%d dist=%d:\n got %q\nwant %q", prof.Name(), text, w, dist, got, want)
					}
				}
			}
		}
	}
}
