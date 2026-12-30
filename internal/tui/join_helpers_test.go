package tui

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestJoinHorizontalTopMatchesLipgloss(t *testing.T) {
	cases := [][]string{
		{},
		{"single"},
		{"a", "b"},
		{"a\nbb", "ccc\nd"},
		{"a\nbb\nccc", "xxxx"},
		{"left\n", "right"},
		{"\x1b[1mred\x1b[0m", "plain"},
		{"中文标题", "abc"},
		{"", ""},
		{"short", "", "wide-block\nsecond"},
		{"🎉\nab", "xy\nzw\nuv"},
	}
	for i, blocks := range cases {
		want := lipgloss.JoinHorizontal(lipgloss.Top, blocks...)
		got := joinHorizontalTop(blocks...)
		if got != want {
			t.Errorf("case %d: joinHorizontalTop mismatch\n got %q\nwant %q", i, got, want)
		}
	}
}

func TestJoinVerticalMatchesLipgloss(t *testing.T) {
	cases := [][]string{
		{},
		{"single"},
		{"a", "bb"},
		{"a\nbb", "ccc"},
		{"a\n", "b"},
		{"\x1b[1mred\x1b[0m", "plain"},
		{"中文", "abcd"},
		{"x", "", "long line"},
		{"one", "two", "three"},
	}
	for i, blocks := range cases {
		wantL := lipgloss.JoinVertical(lipgloss.Left, blocks...)
		if got := joinVerticalLeft(blocks...); got != wantL {
			t.Errorf("case %d: joinVerticalLeft mismatch\n got %q\nwant %q", i, got, wantL)
		}
		wantC := lipgloss.JoinVertical(lipgloss.Center, blocks...)
		if got := joinVerticalCenter(blocks...); got != wantC {
			t.Errorf("case %d: joinVerticalCenter mismatch\n got %q\nwant %q", i, got, wantC)
		}
	}
}
