package tui

import (
	"reflect"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestWrapTextASCIIFastPathMatchesGeneric(t *testing.T) {
	inputs := []string{
		"", "short", "abcdefghij", "ab cd ef gh ij kl",
		"one/two/three/four/five/six", "  leading spaces here", "trailing ",
	}
	// Reference: temporarily force the generic path by running the legacy
	// algorithm directly.
	generic := func(s string, maxW int) []string {
		if maxW <= 0 || strWidth(s) <= maxW {
			return []string{s}
		}
		var lines []string
		rest := s
		for len(rest) > 0 {
			col, consumed, breakAt, hardAt := 0, 0, -1, -1
			r := rest
			for len(r) > 0 {
				cluster, w := ansi.FirstGraphemeCluster(r, ansi.GraphemeWidth)
				clusterLen := len(cluster)
				if col+w > maxW {
					hardAt = consumed
					break
				}
				if cluster == "/" || cluster == " " {
					breakAt = consumed + clusterLen
				}
				col += w
				consumed += clusterLen
				r = r[clusterLen:]
			}
			if hardAt < 0 {
				break
			}
			if breakAt > 0 {
				lines = append(lines, rest[:breakAt])
				rest = strings.TrimLeft(rest[breakAt:], " ")
			} else if hardAt > 0 {
				lines = append(lines, rest[:hardAt])
				rest = rest[hardAt:]
			} else {
				first, _ := ansi.FirstGraphemeCluster(rest, ansi.GraphemeWidth)
				lines = append(lines, first)
				rest = rest[len(first):]
			}
		}
		if rest != "" {
			lines = append(lines, rest)
		}
		return lines
	}
	for _, in := range inputs {
		for _, w := range []int{1, 3, 5, 8, 12, 30} {
			got := wrapText(in, w)
			want := generic(in, w)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("wrapText(%q,%d)=%q want %q", in, w, got, want)
			}
		}
	}
}
