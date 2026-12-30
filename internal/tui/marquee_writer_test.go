package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestWriteMarqueeCenteredMatchesCenterLines(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.Ascii, termenv.ANSI256, termenv.ANSI} {
		lipgloss.SetColorProfile(prof)
		for _, text := range []string{"", "short", "a much longer meta line that overflows the width", "中文标题 · 艺术家"} {
			m := NewMarquee(text, marqueeSep)
			for _, innerW := range []int{0, 6, 20, 40} {
				for _, outerW := range []int{0, 10, 34, 60} {
					var wantB strings.Builder
					var tmp strings.Builder
					m.WriteCentered(&tmp, innerW)
					writeCenterLines(&wantB, tmp.String(), outerW, subtext0, false)
					want := wantB.String()
					var gotB strings.Builder
					if writeMarqueeCentered(&gotB, m, innerW, outerW, subtext0) {
						if got := gotB.String(); got != want {
							t.Fatalf("%s text=%q innerW=%d outerW=%d:\n got %q\nwant %q", prof.Name(), text, innerW, outerW, got, want)
						}
					} else {
						var tmp2 strings.Builder
						m.WriteCentered(&tmp2, innerW)
						var fb strings.Builder
						fb.WriteString(centerLines(tmp2.String(), outerW, subtext0, false))
						if fb.String() != want {
							t.Fatalf("%s fallback mismatch text=%q innerW=%d outerW=%d", prof.Name(), text, innerW, outerW)
						}
					}
				}
			}
		}
	}
}
