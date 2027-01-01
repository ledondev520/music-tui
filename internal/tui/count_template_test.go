package tui

import (
	"fmt"
	"testing"
)

func TestFormatCountTemplateMatchesSprintf(t *testing.T) {
	old := ActiveLang()
	t.Cleanup(func() { SetLang(old) })
	counts := []int{-3, 0, 1, 9, 10, 99, 100, 999, 12345}
	for _, lang := range []Lang{LangEN, LangZH} {
		SetLang(lang)
		for _, tmpl := range []string{T("queue_count"), T("library_count"), "…", "x %d y", "  %d/%d", "pct %d%%", "str %s"} {
			for _, n := range counts {
				got, ok := formatCountTemplate(tmpl, n)
				_, _, simple := splitCountTemplate(tmpl)
				if ok != simple {
					t.Fatalf("lang=%d tmpl=%q n=%d: ok=%v, want %v", lang, tmpl, n, ok, simple)
				}
				if !ok {
					continue
				}
				want := fmt.Sprintf(tmpl, n)
				if got != want {
					t.Fatalf("lang=%d tmpl=%q n=%d: got %q, want %q", lang, tmpl, n, got, want)
				}
				if strWidth(got) != strWidth(want) {
					t.Fatalf("lang=%d tmpl=%q n=%d: width mismatch", lang, tmpl, n)
				}
			}
		}
	}
}
