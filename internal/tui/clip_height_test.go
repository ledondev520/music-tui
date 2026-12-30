package tui

import (
	"strings"
	"testing"
)

func TestClipToTerminalHeightMatchesSplitJoin(t *testing.T) {
	legacy := func(s string, h int) string {
		if h <= 0 {
			return s
		}
		lines := strings.Split(s, "\n")
		if len(lines) <= h {
			return s
		}
		return strings.Join(lines[:h], "\n")
	}
	samples := []string{
		"",
		"a",
		"a\nb\nc",
		"a\nb\nc\n",
		"\n\n\n",
		"one\ntwo\nthree\nfour\nfive",
	}
	for _, s := range samples {
		for _, h := range []int{-1, 0, 1, 2, 3, 10} {
			a := &App{H: h}
			want := legacy(s, h)
			if got := a.clipToTerminalHeight(s); got != want {
				t.Errorf("H=%d s=%q: got %q want %q", h, s, got, want)
			}
		}
	}
}

func TestRenderPanelBorderTallPanelUsesResultBuffer(t *testing.T) {
	// Taller than the internal 64-entry stack buffer.
	var rows []string
	for i := 0; i < 100; i++ {
		rows = append(rows, "row")
	}
	content := strings.Join(rows, "\n")
	got := renderPanelBorder(content, 10, 100)
	want := stylePanelBorder.Width(10).Height(100).Render(content)
	if got != want {
		t.Fatalf("tall panel border mismatch")
	}
}
