package tui

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestStrWidthMatchesANSI(t *testing.T) {
	cases := []string{
		"",
		"hello",
		"01:23 / 04:56",
		"FLAC 04:56",
		"世界",
		"Blue in Green · 器乐",
		"🎵 Hits 🇨🇳",
		"\x1b[31mred\x1b[0m",
		"a\tb",
		"line\nbreak",
		"\x7fdel",
		"mix ASCII 中文 and 🎶",
	}
	for _, s := range cases {
		if got, want := strWidth(s), ansi.StringWidth(s); got != want {
			t.Errorf("strWidth(%q) = %d, want %d", s, got, want)
		}
	}
}

func TestStrWidthASCIIFastPathAllocFree(t *testing.T) {
	allocs := testing.AllocsPerRun(100, func() {
		_ = strWidth("FLAC 04:56  Library  1/5 tracks")
	})
	if allocs != 0 {
		t.Errorf("ASCII strWidth allocated %v times, want 0", allocs)
	}
}
