package tui

import (
	"reflect"
	"testing"
)

func legacyDropShortHints(hints []keyHint, hintWidth func(keyHint) int, available int) []keyHint {
	total := 0
	for _, h := range hints {
		total += hintWidth(h)
	}
	if total <= available {
		return hints
	}
	kept := append([]keyHint(nil), hints...)
	for total > available {
		drop := -1
		for i := len(kept) - 1; i >= 0; i-- {
			if !kept[i].pinned {
				drop = i
				break
			}
		}
		if drop < 0 {
			break
		}
		total -= hintWidth(kept[drop])
		kept = append(kept[:drop], kept[drop+1:]...)
	}
	return kept
}

func TestDropShortHintsMatchesLegacy(t *testing.T) {
	mk := func(n int) []keyHint {
		hints := make([]keyHint, n)
		for i := range hints {
			hints[i] = keyHint{key: "k", label: "lbl", slot: i, pinned: i == 0 || i == 1 || i == 5}
		}
		return hints
	}
	for _, n := range []int{1, 3, 6, 8} {
		for _, avail := range []int{0, 10, 20, 30, 40, 60, 80, 200} {
			base := mk(n)
			got := dropShortHints(append([]keyHint(nil), base...), hintWidth, avail)
			want := legacyDropShortHints(append([]keyHint(nil), base...), hintWidth, avail)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("n=%d avail=%d:\n got %+v\nwant %+v", n, avail, got, want)
			}
		}
	}
}
