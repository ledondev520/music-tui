package tui

import "testing"

func TestMarqueeRenderCentered(t *testing.T) {
	m := NewMarquee("abc", marqueeSep)
	if got := m.RenderCentered(0); got != "" {
		t.Fatalf("width 0 = %q, want empty", got)
	}
	if got := m.RenderCentered(-3); got != "" {
		t.Fatalf("negative width = %q, want empty", got)
	}
	// Fits: odd pad puts the extra space on the right (" abc " for width 5).
	if got := m.RenderCentered(5); got != " abc " {
		t.Fatalf("width 5 = %q, want %q", got, " abc ")
	}
	if got := m.RenderCentered(9); got != "   abc   " || strWidth(got) != 9 {
		t.Fatalf("width 9 = %q width %d", got, strWidth(got))
	}
	// Overflowing text returns a scrolling window of exactly width columns.
	long := NewMarquee("a fairly long title that scrolls", marqueeSep)
	got := long.RenderCentered(6)
	if w := strWidth(got); w != 6 {
		t.Fatalf("overflow window = %q width %d, want 6", got, w)
	}
	// CJK characters are measured by display width, not bytes.
	cjk := NewMarquee("歌词", marqueeSep)
	centered := cjk.RenderCentered(6)
	if strWidth(centered) != 6 || centered != " 歌词 " {
		t.Fatalf("cjk centered = %q width %d", centered, strWidth(centered))
	}
}
