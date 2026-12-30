package tui

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// legacyLyricStyle mirrors the old lipgloss style table so the new
// colour/bold lookup can be checked against it for every distance.
func legacyLyricStyle(dist int, isActive bool) lipgloss.Style {
	mk := func(colour string, bold bool) lipgloss.Style {
		s := lipgloss.NewStyle().Foreground(lipgloss.Color(colour)).Align(lipgloss.Center)
		if bold {
			s = s.Bold(true)
		}
		return s
	}
	if dist == 0 {
		if isActive {
			return mk(mauve, true)
		}
		return mk(mauve, false)
	}
	colours := []string{"", "", subtext1, subtext1, subtext0, subtext0, overlay2, overlay2, overlay1, overlay1, overlay0}
	idx := dist + 1
	if idx >= len(colours) {
		idx = len(colours) - 1
	}
	return mk(colours[idx], false)
}

func TestLyricLineCenteredMatchesLipgloss(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })

	texts := []string{"", "Short", "一生所爱 · 卢冠廷", "A somewhat long lyric line here"}
	widths := []int{0, 12, 30}
	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.ANSI256, termenv.ANSI, termenv.Ascii} {
		lipgloss.SetColorProfile(prof)
		for dist := 0; dist <= 12; dist++ {
			for _, active := range []bool{false, true} {
				if dist > 0 && active {
					continue
				}
				for _, w := range widths {
					for _, text := range texts {
						want := legacyLyricStyle(dist, active).Width(w).Render(text)
						got := lyricLineCentered(text, w, dist, active)
						if got != want {
							t.Errorf("%s dist=%d active=%v w=%d text=%q: got %q want %q",
								prof.Name(), dist, active, w, text, got, want)
						}
					}
				}
			}
		}
	}
}

func TestLyricPlainMatchesLipgloss(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.ANSI256, termenv.ANSI, termenv.Ascii} {
		lipgloss.SetColorProfile(prof)
		for _, w := range []int{0, 16, 40} {
			for _, text := range []string{"", "Plain lyric", "纯音乐"} {
				want := lipgloss.NewStyle().Foreground(lipgloss.Color(subtext0)).Align(lipgloss.Center).Width(w).Render(text)
				if got := centerLines(text, w, subtext0, false); got != want {
					t.Errorf("%s w=%d text=%q: got %q want %q", prof.Name(), w, text, got, want)
				}
			}
		}
	}
}
