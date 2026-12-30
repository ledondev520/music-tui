package tui

import (
	"fmt"
	"testing"
)

func TestFormatScanProgressMatchesSprintf(t *testing.T) {
	for _, lang := range []Lang{LangEN, LangZH} {
		old := ActiveLang()
		SetLang(lang)
		tmpl := T("scanning_progress")
		for _, c := range [][2]int{{0, 0}, {1, 10}, {9, 100}, {100, 1000}, {999, 1000}} {
			want := fmt.Sprintf(tmpl, c[0], c[1])
			if got := formatScanProgress(tmpl, c[0], c[1]); got != want {
				t.Fatalf("lang=%v %v got %q want %q", lang, c, got, want)
			}
		}
		// Non-simple template must fall back to fmt.Sprintf.
		if got := formatScanProgress("x %d", 3, 4); got != "x 3%!(EXTRA int=4)" {
			t.Fatalf("fallback mismatch: %q", got)
		}
		SetLang(old)
	}
}
