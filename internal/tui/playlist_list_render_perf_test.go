package tui

import (
	"strings"
	"testing"
)

func TestWriteFitWidthLeftRowMatchesFitWidthLeft(t *testing.T) {
	cases := []struct {
		pre, suf string
		n, w     int
	}{
		{"", " tracks", 1234, 12},
		{"", " tracks", 1234, 4},
		{"", " tracks", 1234, 1},
		{"", " tracks", 1234, 0},
		{"", " 首", 1234, 4},
		{"", " 首", 1234, 3},
		{"", " 首", 1234, 2},
		{"", " 首", 1234, 0},
		{"", " 首", 12, 8},
		{"", "", 7, 1},
		{"x", "y", 999999, 3},
		{"", " tracks", 0, 10},
	}
	for _, tc := range cases {
		var b strings.Builder
		writeFitWidthLeftRow(&b, tc.pre, tc.n, tc.suf, tc.w)
		got := b.String()
		want := fitWidthLeft(tc.pre+itoaTest(tc.n)+tc.suf, tc.w)
		if got != want {
			t.Errorf("writeFitWidthLeftRow(%q,%d,%q,%d) = %q, want %q", tc.pre, tc.n, tc.suf, tc.w, got, want)
		}
	}
}

func itoaTest(n int) string {
	var b []byte
	b = appendIntBytes(b, n)
	return string(b)
}

func TestIsPrintableASCIIBytes(t *testing.T) {
	for _, s := range []string{"", "abc", "12 tracks", "~", " a "} {
		if !isPrintableASCIIBytes([]byte(s)) || !isPrintableASCII(s) {
			t.Errorf("%q should be printable ASCII", s)
		}
	}
	for _, s := range []string{"a b\x00", "中文", "a\tb", "\x1b[0m", "首"} {
		if isPrintableASCIIBytes([]byte(s)) || isPrintableASCII(s) {
			t.Errorf("%q should not be printable ASCII", s)
		}
	}
}
