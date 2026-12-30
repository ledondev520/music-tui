package tui

import (
	"strings"
	"testing"
)

// legacySGREmpty mirrors the previous strings.Split-based implementation.
func legacySGRLeavesStyle(params string, active bool) bool {
	if params == "" {
		return false
	}
	for _, p := range strings.Split(params, ";") {
		if p == "" || p == "0" {
			active = false
		} else {
			active = true
		}
	}
	return active
}

func TestSGRLeavesStyleByteScanMatchesSplit(t *testing.T) {
	params := []string{"", ";", ";;", "0", "00", "0;", ";0", "1", "1;0", "0;1", "38;2;1;2;3", "38;5;0", "38;5;0;1", ";1;", "1;;0", "10", "38;2;0;0;0"}
	for _, p := range params {
		for _, in := range []bool{false, true} {
			want := legacySGRLeavesStyle(p, in)
			if got := sgrLeavesStyle(p); got != want {
				t.Errorf("sgrLeavesStyle(%q, %v) = %v, want %v", p, in, got, want)
			}
		}
	}
}
