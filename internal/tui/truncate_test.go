package tui

import (
	"testing"
)

func TestTruncate(t *testing.T) {
	cases := []struct {
		name string
		in   string
		w    int
		want string
	}{
		{"short", "abc", 5, "abc"},
		{"exact", "abcde", 5, "abcde"},
		{"ascii cut", "abcdef", 4, "abc…"},
		{"max 1", "abcdef", 1, "…"},
		{"max 0", "abcdef", 0, ""},
		{"max negative", "abcdef", -3, ""},
		{"cjk cut", "一二三四五", 5, "一二…"},
		{"cjk exact", "一二", 4, "一二"},
		{"emoji cut", "😀😀😀", 4, "😀…"},
		{"ansi styled", "\x1b[31mabcdef\x1b[0m", 4, "\x1b[31mabc…\x1b[0m"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := truncate(tc.in, tc.w); got != tc.want {
				t.Fatalf("truncate(%q,%d) = %q, want %q", tc.in, tc.w, got, tc.want)
			}
			if w := strWidth(truncate(tc.in, tc.w)); tc.w > 1 && w > tc.w {
				t.Fatalf("width %d exceeds %d", w, tc.w)
			}
		})
	}
}

func TestFitWidthMatchesPadTruncate(t *testing.T) {
	inputs := []string{"", "abc", "abcdef", "一二三四五", "a中文b", "🎉🎉🎉", "Kind of Blue · Miles Davis"}
	for _, s := range inputs {
		for _, w := range []int{-1, 0, 1, 2, 3, 5, 8, 20} {
			wantR := padRight(truncate(s, w), w)
			if w <= 0 {
				wantR = ""
			}
			if got := fitWidth(s, w); got != wantR {
				t.Errorf("fitWidth(%q,%d) = %q, want %q", s, w, got, wantR)
			}
			wantL := padLeft(truncate(s, w), w)
			if w <= 0 {
				wantL = ""
			}
			if got := fitWidthLeft(s, w); got != wantL {
				t.Errorf("fitWidthLeft(%q,%d) = %q, want %q", s, w, got, wantL)
			}
		}
	}
}
