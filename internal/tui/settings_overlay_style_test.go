package tui

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestSettingsOverlayStylesMatchLipgloss(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })

	label := "Language   "
	val := "English"
	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.ANSI256, termenv.ANSI, termenv.Ascii} {
		lipgloss.SetColorProfile(prof)
		inactiveLabel := lipgloss.NewStyle().Foreground(lipgloss.Color(lavender)).Bold(true).Render(label)
		if got := settingsLabel(label, false); got != inactiveLabel {
			t.Errorf("%s inactive label: got %q want %q", prof.Name(), got, inactiveLabel)
		}
		activeLabel := lipgloss.NewStyle().Foreground(lipgloss.Color(mauve)).Background(lipgloss.Color(surface0)).Bold(true).Render(label)
		if got := settingsLabel(label, true); got != activeLabel {
			t.Errorf("%s active label: got %q want %q", prof.Name(), got, activeLabel)
		}
		inactiveVal := lipgloss.NewStyle().Foreground(lipgloss.Color(text)).Render(val)
		if got := settingsValue(val, false); got != inactiveVal {
			t.Errorf("%s inactive value: got %q want %q", prof.Name(), got, inactiveVal)
		}
		activeVal := lipgloss.NewStyle().Foreground(lipgloss.Color(text)).Background(lipgloss.Color(surface0)).Render(val)
		if got := settingsValue(val, true); got != activeVal {
			t.Errorf("%s active value: got %q want %q", prof.Name(), got, activeVal)
		}
		for _, lineW := range []int{0, 3, 20, 40} {
			for _, line := range []string{"", "abc", "语言"} {
				want := lipgloss.NewStyle().Background(lipgloss.Color(surface0)).Width(lineW).Render(line)
				if got := settingsRowLine(line, lineW); got != want {
					t.Errorf("%s row %d %q: got %q want %q", prof.Name(), lineW, line, got, want)
				}
			}
		}
	}
}
