package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func legacyCenteredBlock(block string, w int) string {
	var sb strings.Builder
	writeCenteredBlock(&sb, block, w)
	return sb.String()
}

func TestCenteredCachedBlockMatchesLegacy(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	blocks := []string{
		"",
		"single",
		"line one\nline two",
		"短行\n很长的中文行内容测试\nemoji 🎵 line",
		"tab\tline\nsecond",
		"carriage\rreturn",
		"a\nbb\nccc\ndddd\neeeee",
		strings.Repeat("x", 30) + "\n" + strings.Repeat("y", 10),
	}
	for _, prof := range []termenv.Profile{termenv.Ascii, termenv.ANSI256, termenv.TrueColor} {
		lipgloss.SetColorProfile(prof)
		for _, w := range []int{0, 1, 5, 12, 20, 40} {
			for _, b := range blocks {
				a := &App{}
				want := legacyCenteredBlock(b, w)
				got := a.centeredCachedBlock(b, w)
				if got != want {
					t.Fatalf("profile=%s w=%d block=%q: got %q want %q", prof.Name(), w, b, got, want)
				}
				// Second call hits the cache and must stay identical.
				if got2 := a.centeredCachedBlock(b, w); got2 != want {
					t.Fatalf("profile=%s w=%d cached mismatch for %q", prof.Name(), w, b)
				}
			}
		}
	}
}

func TestCenteredCachedBlockInvalidatesOnWidthProfileAndBlock(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	lipgloss.SetColorProfile(termenv.Ascii)
	a := &App{}
	cover := "ab\ncd"
	first := a.centeredCachedBlock(cover, 10)
	if first != legacyCenteredBlock(cover, 10) {
		t.Fatalf("first = %q", first)
	}
	// Width change recomputes.
	wide := a.centeredCachedBlock(cover, 16)
	if wide != legacyCenteredBlock(cover, 16) || wide == first {
		t.Fatalf("width change not applied: %q", wide)
	}
	// Different block with same length recomputes (content comparison, not len only).
	other := "ef\ngh"
	if got := a.centeredCachedBlock(other, 16); got != legacyCenteredBlock(other, 16) {
		t.Fatalf("block change not applied: %q", got)
	}
	// Profile change recomputes (same Ascii output here, but cache key updates).
	lipgloss.SetColorProfile(termenv.TrueColor)
	_ = a.centeredCachedBlock(cover, 16)
	if a.coverCenteredProfile != profileID() {
		t.Fatalf("profile cache key = %d, want %d", a.coverCenteredProfile, profileID())
	}
	// Block with a line wider than w falls back and is not cached as centred.
	got := a.centeredCachedBlock("abcdefghijkl\nx", 4)
	if got != legacyCenteredBlock("abcdefghijkl\nx", 4) {
		t.Fatalf("wide fallback mismatch")
	}
}
