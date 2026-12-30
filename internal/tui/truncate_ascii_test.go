package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestTruncateASCIIMatchesAnsiTruncate(t *testing.T) {
	texts := []string{
		strings.Repeat("a", 40),
		"Album · Artist · Title",
		"has\ttab and text",
		"\x1b[1mstyled\x1b[0m text",
		"中文标题测试 something",
		"emoji 🎉 and text",
	}
	for _, s := range texts {
		for w := 0; w <= 20; w++ {
			want := truncateLegacy(s, w)
			if got := truncate(s, w); got != want {
				t.Errorf("truncate(%q, %d) = %q, want %q", s, w, got, want)
			}
		}
	}
}

func truncateLegacy(s string, maxW int) string {
	if maxW <= 0 {
		return ""
	}
	if strWidth(s) <= maxW {
		return s
	}
	if maxW == 1 {
		return "…"
	}
	return ansi.Truncate(s, maxW, "…")
}
