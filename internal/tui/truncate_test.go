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
