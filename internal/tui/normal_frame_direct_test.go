package tui

import (
	"strings"
	"testing"
)

func TestBlockLinesWidth(t *testing.T) {
	cases := []struct {
		s  string
		w  int
		ok bool
	}{
		{"", 4, false},
		{"abcd", 4, true},
		{"abcd\nabcd", 4, true},
		{"abcd\nabc", 4, false},
		{"abcde", 4, false},
		{"abcd\n", 4, false}, // trailing empty line has width 0 != 4
	}
	for _, c := range cases {
		if got := blockLinesWidth(c.s, c.w); got != c.ok {
			t.Errorf("blockLinesWidth(%q,%d)=%v want %v", c.s, c.w, got, c.ok)
		}
	}
	// A joined frame from equal-width blocks equals joinVerticalLeft output.
	tab := strings.Repeat("a", 10)
	body := strings.Repeat(strings.Repeat("b", 10), 2)
	body = body[:10] + "\n" + body[10:]
	status := strings.Repeat("c", 10)
	if !blockLinesWidth(tab, 10) || !blockLinesWidth(body, 10) || !blockLinesWidth(status, 10) {
		t.Fatal("expected equal widths")
	}
	want := joinVerticalLeft(tab, body, status)
	got := tab + "\n" + body + "\n" + status
	if got != want {
		t.Fatalf("direct join mismatch:\n got %q\nwant %q", got, want)
	}
}
