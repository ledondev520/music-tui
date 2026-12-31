package tui

import (
	"strings"
	"testing"
)

// TestRenderCenteredPanelBorderMatchesLegacy verifies the fused
// centerBlock + renderPanelBorder path emits byte-identical output to the
// legacy composition for fitting, overflowing, styled and narrow inputs.
func TestRenderCenteredPanelBorderMatchesLegacy(t *testing.T) {
	cases := []struct {
		name    string
		content string
		w, h    int
	}{
		{"empty", "", 10, 3},
		{"short lines", "abc\nde", 10, 5},
		{"exact width", "0123456789\n0123456789", 10, 2},
		{"more lines than height", "a\nb\nc\nd\ne", 10, 3},
		{"fewer lines", "abc", 10, 8},
		{"styled closed", "\x1b[38;2;1;2;3mabc\x1b[0m", 10, 4},
		{"open style", "\x1b[1mabc", 10, 4},
		{"overflow", strings.Repeat("x", 12), 10, 3},
		{"tab", "a\tb", 10, 3},
		{"cjk", "中文标题", 10, 3},
		{"emoji", "🎉🎉", 10, 3},
		{"zero width", "abc", 0, 3},
		{"narrow", "abc", 1, 2},
		{"one row", "x", 1, 1},
	}
	for _, tc := range cases {
		want := renderPanelBorder(centerBlock(tc.content, tc.w, tc.h), tc.w, tc.h)
		got := renderCenteredPanelBorder(tc.content, tc.w, tc.h)
		if !got.ok {
			if tc.w > 0 && tc.h > 0 && !strings.Contains(tc.content, "\t") &&
				panelBorderFits(centerBlock(tc.content, tc.w, tc.h), tc.w) && tc.name != "overflow" {
				t.Errorf("%s: expected direct path for valid content", tc.name)
			}
			continue
		}
		if got.text != want {
			t.Errorf("%s: renderCenteredPanelBorder mismatch\n got %q\nwant %q", tc.name, got.text, want)
		}
		if got.width != tc.w+2 {
			t.Errorf("%s: width = %d, want %d", tc.name, got.width, tc.w+2)
		}
	}
}

// TestJoinPanelBlocksMatchesJoinHorizontal verifies the geometry-aware join
// is byte-identical to joinHorizontalTop for equal and unequal panel heights.
func TestJoinPanelBlocksMatchesJoinHorizontal(t *testing.T) {
	cases := []struct {
		name string
		l, r panelBlock
	}{
		{"same height", panelBlock{text: "L1\nL2", width: 2, rows: 2, ok: true}, panelBlock{text: "R1\nR2", width: 2, rows: 2, ok: true}},
		{"right shorter", panelBlock{text: "L1\nL2\nL3", width: 2, rows: 3, ok: true}, panelBlock{text: "R1", width: 2, rows: 1, ok: true}},
		{"left shorter", panelBlock{text: "L1", width: 2, rows: 1, ok: true}, panelBlock{text: "R1\nR2", width: 2, rows: 2, ok: true}},
	}
	for _, tc := range cases {
		want := joinHorizontalTop(tc.l.text, tc.r.text)
		got, width, ok := joinPanelBlocks(tc.l, tc.r)
		if !ok {
			t.Fatalf("%s: joinPanelBlocks returned ok=false", tc.name)
		}
		if got != want {
			t.Errorf("%s: mismatch\n got %q\nwant %q", tc.name, got, want)
		}
		if width != tc.l.width+tc.r.width {
			t.Errorf("%s: width = %d, want %d", tc.name, width, tc.l.width+tc.r.width)
		}
	}
	if _, _, ok := joinPanelBlocks(panelBlock{}, panelBlock{}); ok {
		t.Error("incomplete blocks must not take the fast join")
	}
}

// TestViewNormalMatchesNonFastFrame verifies the normal-view frame that uses
// the panel-geometry fast path is byte-identical to the same frame rendered
// without the width-known flags.
func TestViewNormalMatchesNonFastFrame(t *testing.T) {
	a := perfFrameApp()
	fast := a.View()
	a.bodyWidthKnown = false
	a.frameLeftPanel = panelBlock{}
	a.frameRightPanel = panelBlock{}
	slow, widthSafe := a.renderUnclippedWidthSafe()
	if widthSafe {
		slow = a.clipToTerminalHeight(slow)
	} else {
		slow = a.clipToTerminalHeight(a.clipToTerminal(slow))
	}
	if fast != slow {
		t.Fatalf("fast frame differs from slow frame\nfast: %q\nslow: %q", fast, slow)
	}
}
