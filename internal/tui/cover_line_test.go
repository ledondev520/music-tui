package tui

import (
	"strings"
	"testing"
)

func TestWriteCenteredBlockMatchesCenterLines(t *testing.T) {
	blocks := []string{
		"single",
		"ab\ncd\nef",
		"short\nlonger line",
		"",
		"\n",
		"x\ty",
		"wide line beyond width\nshort",
	}
	for _, b := range blocks {
		for _, w := range []int{0, 1, 5, 14, 30} {
			var gotB strings.Builder
			writeCenteredBlock(&gotB, b, w)
			want := centerLines(b, w, "", false)
			if got := gotB.String(); got != want {
				t.Errorf("block=%q w=%d: got %q want %q", b, w, got, want)
			}
		}
	}
}
