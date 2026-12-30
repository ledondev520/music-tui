package tui

import (
	"fmt"
	"strings"
	"testing"
)

func TestQueueCountTextMatchesFormat(t *testing.T) {
	oldLang := ActiveLang()
	t.Cleanup(func() { SetLang(oldLang) })
	for _, lang := range []Lang{LangEN, LangZH} {
		SetLang(lang)
		for _, n := range []int{0, 1, 9, 10, 99, 100, 999, 1000} {
			pre, suf, ok := splitCountTemplate(T("queue_count"))
			if !ok {
				t.Fatalf("queue_count template not simple for lang %v", lang)
			}
			want := " " + fmt.Sprintf(T("queue_count"), n) + " "
			var b strings.Builder
			b.WriteByte(' ')
			b.WriteString(pre)
			writeIntBytes(&b, n)
			b.WriteString(suf)
			b.WriteByte(' ')
			if b.String() != want {
				t.Fatalf("lang=%v n=%d got %q want %q", lang, n, b.String(), want)
			}
			if 2+strWidth(pre)+digitsWidth(n)+strWidth(suf) != strWidth(want) {
				t.Fatalf("lang=%v n=%d width mismatch", lang, n)
			}
		}
	}
}
