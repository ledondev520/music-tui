package tui

import (
	"strings"
	"testing"
)

func TestRenderPanelBorderFastPathMatchesStyle(t *testing.T) {
	cases := []struct {
		name    string
		content string
		w, h    int
	}{
		{"empty", "", 10, 3},
		{"single short", "abc", 10, 1},
		{"single exact", "abcdefghij", 10, 1},
		{"multi with blanks", "a\n\nbbbb", 10, 5},
		{"more lines than height", "a\nb\nc\nd", 10, 2},
		{"fewer lines than height", "abc", 10, 6},
		{"styled closed", "\x1b[1;38;2;1;2;3mabc\x1b[0m", 10, 2},
		{"styled open at end", "\x1b[1mabc", 10, 2},
		{"styled open then reset", "\x1b[1mab\x1b[0mcd", 10, 2},
		{"overflow line", strings.Repeat("x", 12), 10, 2},
		{"tab in content", "a\tb", 10, 1},
		{"carriage return", "a\rb", 10, 1},
		{"cjk fits", "中文标题", 10, 1},
		{"cjk overflow", "中文标题测试字符", 10, 1},
		{"emoji fits", "🎉🎉", 10, 1},
		{"emoji overflow", "🎉🎉🎉🎉🎉🎉", 10, 1},
		{"zero width", "abc", 0, 2},
		{"negative height", "abc", 10, -1},
		{"inner one", "x", 1, 1},
	}
	for _, tc := range cases {
		want := stylePanelBorder.Width(tc.w).Height(tc.h).Render(tc.content)
		got := renderPanelBorder(tc.content, tc.w, tc.h)
		if got != want {
			t.Errorf("%s: renderPanelBorder mismatch\n got %q\nwant %q", tc.name, got, want)
		}
	}
}

func TestPanelBorderFits(t *testing.T) {
	if !panelBorderFits("abc\ndef", 3) {
		t.Error("plain lines of exact width should fit")
	}
	if panelBorderFits("abcd", 3) {
		t.Error("line wider than innerW must not fit")
	}
	if panelBorderFits("\x1b[1mabc", 5) {
		t.Error("line ending with an active SGR style must not fit")
	}
	if !panelBorderFits("\x1b[1mabc\x1b[0m", 5) {
		t.Error("line with a closed SGR style should fit")
	}
	if panelBorderFits("a\tb", 5) || panelBorderFits("a\rb", 5) {
		t.Error("tab and carriage return must fall back")
	}
}

func TestSGRLeavesStyle(t *testing.T) {
	cases := []struct {
		params string
		in     bool
		want   bool
	}{
		{"", true, false},
		{"0", true, false},
		{"1;38;2;1;2;3", false, true},
		{"1;0", true, false},
		{"0;1", false, true},
		{"31;0;1;4", true, true},
	}
	for _, tc := range cases {
		if got := sgrLeavesStyle(tc.params, tc.in); got != tc.want {
			t.Errorf("sgrLeavesStyle(%q, %v) = %v, want %v", tc.params, tc.in, got, tc.want)
		}
	}
}
