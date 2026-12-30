package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestClipToWidthFastPathMatchesMaxWidth(t *testing.T) {
	cases := []struct {
		s string
		w int
	}{
		{"short", 20},
		{"exact width", 11},
		{"", 5},
		{strings.Repeat("x", 30), 10},
		{"中文标题测试", 10},
		{"🎉🎉🎉", 4},
		{"\x1b[38;2;1;2;3mstyled\x1b[m", 20},
		{"\x1b[38;2;1;2;3mstyled-wide\x1b[m", 5},
		{"line1\nline2", 20},
		{"a\tb", 20},
		{"a\rb", 20},
		{"short", 0},
		{"short", -3},
		{"\x1b[1m宽字符标题\x1b[0m", 6},
	}
	for _, tc := range cases {
		want := lipgloss.NewStyle().MaxWidth(tc.w).Render(tc.s)
		got := clipToWidth(tc.s, tc.w)
		if got != want {
			t.Errorf("clipToWidth(%q, %d) = %q, want %q", tc.s, tc.w, got, want)
		}
	}
}

func TestClipToWidthFastPathReturnsInputWhenFitting(t *testing.T) {
	s := "\x1b[38;2;1;2;3m短\x1b[0m"
	if got := clipToWidth(s, 10); got != s {
		t.Fatalf("clipToWidth fit returned %q, want unchanged input", got)
	}
}
