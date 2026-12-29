package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestClipOverlayRowFastPathMatchesMaxWidth(t *testing.T) {
	cases := []struct {
		s string
		w int
	}{
		{"short", 20},
		{"exact width", 11},
		{strings.Repeat("x", 30), 10},
		{"中文标题测试", 10},
		{"\x1b[38;2;1;2;3mstyled\x1b[m", 20},
		{"\x1b[38;2;1;2;3mstyled-wide\x1b[m", 5},
		{"line1\nline2", 20},
		{"a\tb", 20},
	}
	for _, tc := range cases {
		style := lipgloss.NewStyle().MaxWidth(tc.w)
		want := style.Render(tc.s)
		got := clipOverlayRow(tc.s, tc.w, style)
		if got != want {
			t.Errorf("clipOverlayRow(%q, %d) = %q, want %q", tc.s, tc.w, got, want)
		}
	}
}
