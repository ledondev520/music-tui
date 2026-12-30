package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// TestRenderOverlayBoxRowsMatchesSized locks the pre-measured box renderer to
// the string-based renderer across profiles, control characters, wide glyphs
// and rows wider than innerW (which must take the lipgloss fallback).
func TestRenderOverlayBoxRowsMatchesSized(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })

	rowSets := [][]string{
		{"title", "abc"},
		{"", ""},
		{"abc", "ab"},
		{"\x1b[38;2;1;2;3mwide styled row\x1b[0m", "x"},
		{"tab\trow", "ok"},
		{"line\nbreak", "ok"},
		{"中文标题", "abc"},
		{"\r", "ok"},
	}
	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.ANSI256, termenv.ANSI, termenv.Ascii} {
		lipgloss.SetColorProfile(prof)
		for _, rows := range rowSets {
			for _, innerW := range []int{0, 1, 4, 8, 40} {
				want, wantW := renderOverlayBoxSized(rows, innerW)
				measured := make([]overlayBoxRow, len(rows))
				for i, r := range rows {
					measured[i] = overlayBoxRow{text: r, width: -1}
				}
				got, gotW := renderOverlayBoxRows(measured, innerW)
				if got != want || gotW != wantW {
					t.Fatalf("%s rows=%q w=%d:\n got %q (w=%d)\nwant %q (w=%d)",
						prof.Name(), rows, innerW, got, gotW, want, wantW)
				}
			}
		}
	}
}

// TestRenderOverlayBoxRowsUsesPrecomputedWidths verifies that widths already
// carried by rows are trusted, and that the fallback path rebuilds the plain
// row slice.
func TestRenderOverlayBoxRowsUsesPrecomputedWidths(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	lipgloss.SetColorProfile(termenv.Ascii)

	rows := []overlayBoxRow{
		{text: "alpha", width: 5},
		{text: "b", width: 1},
	}
	got, w := renderOverlayBoxRows(rows, 20)
	if w != 11 { // widest 5 + border(2) + padding(4)
		t.Fatalf("box width = %d, want 11", w)
	}
	if !strings.Contains(got, "│  alpha  │") {
		t.Fatalf("box missing padded alpha row:\n%s", got)
	}
	if !strings.Contains(got, "│  b      │") {
		t.Fatalf("box missing padded b row:\n%s", got)
	}
}

// TestClipRowMeasuredReportsWidth checks the clipping helper: fitting rows
// keep their measured width, over-wide rows are rendered through MaxWidth and
// left unmeasured for the box renderer.
func TestClipRowMeasuredReportsWidth(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	lipgloss.SetColorProfile(termenv.Ascii)

	var style lipgloss.Style
	ready := false
	fit := clipRowMeasured("abc", 5, &style, &ready)
	if fit.text != "abc" || fit.width != 3 {
		t.Fatalf("fit row = %+v, want abc/3", fit)
	}
	if ready {
		t.Fatal("clip style built for a fitting row")
	}
	wide := clipRowMeasured("abcdefgh", 3, &style, &ready)
	if wide.width != -1 || !ready {
		t.Fatalf("wide row = %+v ready=%v, want unmeasured and style built", wide, ready)
	}
	if strWidth(wide.text) > 3 {
		t.Fatalf("clipped row %q is wider than 3", wide.text)
	}
}
