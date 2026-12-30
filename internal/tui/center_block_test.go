package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestCenterBlockMatchesPlace(t *testing.T) {
	inputs := []string{
		"",
		"a",
		"abc",
		"line1\nline2",
		"short\nlonger line",
		"\x1b[1;38;2;1;2;3mstyled\x1b[0m",
		"\x1b[1m宽字符\x1b[0m",
		"🎉🎉",
		strings.Repeat("x", 30),
		"a\n\nbbbb\n",
		"中文\n标题",
	}
	sizes := [][2]int{{0, 0}, {1, 1}, {5, 3}, {10, 1}, {1, 5}, {12, 4}, {40, 20}, {3, 2}}
	for _, in := range inputs {
		for _, sz := range sizes {
			want := lipgloss.Place(sz[0], sz[1], lipgloss.Center, lipgloss.Center, in)
			got := centerBlock(in, sz[0], sz[1])
			if got != want {
				t.Errorf("centerBlock(%q, %d, %d) = %q, want %q", in, sz[0], sz[1], got, want)
			}
		}
	}
}
