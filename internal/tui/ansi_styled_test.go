package tui

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestAnsiStyledMatchesLipglossTrueColor(t *testing.T) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })

	cases := []struct {
		s      string
		fg, bg string
		bold   bool
		style  lipgloss.Style
	}{
		{"abc", subtext0, "", false, lipgloss.NewStyle().Foreground(lipgloss.Color(subtext0))},
		{"┌─┐", mauve, "", true, lipgloss.NewStyle().Foreground(lipgloss.Color(mauve)).Bold(true)},
		{"x", blue, surface0, true, lipgloss.NewStyle().Foreground(lipgloss.Color(blue)).Background(lipgloss.Color(surface0)).Bold(true)},
		{"x", "", surface0, false, lipgloss.NewStyle().Background(lipgloss.Color(surface0))},
		{"x", "", "", true, lipgloss.NewStyle().Bold(true)},
		{"", text, surface0, true, lipgloss.NewStyle().Foreground(lipgloss.Color(text)).Background(lipgloss.Color(surface0)).Bold(true)},
	}
	for _, tc := range cases {
		want := tc.style.Render(tc.s)
		got := ansiStyled(tc.s, tc.fg, tc.bg, tc.bold)
		if got != want {
			t.Errorf("ansiStyled(%q,%q,%q,%v) = %q, want %q", tc.s, tc.fg, tc.bg, tc.bold, got, want)
		}
	}
}

func TestAnsiStyledAsciiProfileReturnsPlain(t *testing.T) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.Ascii)
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })

	if got := ansiStyled("abc", text, surface0, true); got != "abc" {
		t.Errorf("Ascii ansiStyled = %q, want plain", got)
	}
	if got := ansiStyled("abc", "", "", false); got != "abc" {
		t.Errorf("unstyled ansiStyled = %q, want plain", got)
	}
}

func TestAnsiStyledMatchesLipglossQuantizedProfiles(t *testing.T) {
	for _, prof := range []termenv.Profile{termenv.ANSI256, termenv.ANSI} {
		old := lipgloss.ColorProfile()
		lipgloss.SetColorProfile(prof)
		want := lipgloss.NewStyle().Foreground(lipgloss.Color(blue)).Background(lipgloss.Color(surface0)).Bold(true).Render("abc")
		got := ansiStyled("abc", blue, surface0, true)
		lipgloss.SetColorProfile(old)
		if got != want {
			t.Errorf("profile %s: ansiStyled = %q, want %q", prof.Name(), got, want)
		}
	}
}
