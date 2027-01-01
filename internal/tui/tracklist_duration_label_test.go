package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestWriteTrackListDurationLabelMatchesSprintf(t *testing.T) {
	old := ActiveLang()
	t.Cleanup(func() { SetLang(old) })
	durations := []time.Duration{
		-5 * time.Second, 0, time.Second, 45 * time.Second, 59*time.Second + 999*time.Millisecond,
		3*time.Minute + 5*time.Second, 59*time.Minute + 59*time.Second, time.Hour,
		time.Hour + 2*time.Minute + 3*time.Second, 9*time.Hour + 59*time.Minute + 59*time.Second,
		10*time.Hour + 1*time.Minute + 1*time.Second, 100 * time.Hour,
	}
	templates := []string{
		" · %s",
		" · %s",
		" (%s)",
		"no placeholder",
		"two %s and %s",
		"",
	}
	for _, lang := range []Lang{LangEN, LangZH} {
		SetLang(lang)
		zhTmpl := " · %s"
		for i, d := range durations {
			for j, tmpl := range append([]string{T("track_list_total_duration")}, templates...) {
				var b strings.Builder
				w := writeTrackListDurationLabel(&b, tmpl, d)
				label := formatQueueTotalDuration(d)
				var want string
				if label != "" {
					want = fmt.Sprintf(tmpl, label)
				}
				if b.String() != want {
					t.Fatalf("lang=%d dur=%v tmpl#%d(%q): got %q, want %q", lang, d, j, tmpl, b.String(), want)
				}
				if w != strWidth(want) {
					t.Fatalf("lang=%d dur=%v tmpl#%d: width=%d, want %d", lang, d, j, w, strWidth(want))
				}
			}
			// The literal zh template used by both languages must also match.
			var b strings.Builder
			w := writeTrackListDurationLabel(&b, zhTmpl, d)
			label := formatQueueTotalDuration(d)
			want := ""
			if label != "" {
				want = " · " + label
			}
			if b.String() != want || w != strWidth(want) {
				t.Fatalf("zh tmpl dur %d: got %q w=%d want %q", i, b.String(), w, want)
			}
		}
	}
}

func TestWriteQueueTotalDurationMatchesFormat(t *testing.T) {
	for _, d := range []time.Duration{-time.Second, 0, 999 * time.Millisecond, time.Second, 61 * time.Second,
		time.Hour, 2*time.Hour + 3*time.Minute + 4*time.Second, 7*time.Hour + 59*time.Minute + 59*time.Second} {
		var b strings.Builder
		ok := writeQueueTotalDuration(&b, d)
		want := formatQueueTotalDuration(d)
		if ok != (want != "") {
			t.Fatalf("dur=%v: ok=%v want=%q", d, ok, want)
		}
		if b.String() != want {
			t.Fatalf("dur=%v: got %q want %q", d, b.String(), want)
		}
		if w := queueTotalDurationWidth(d); w != strWidth(want) {
			t.Fatalf("dur=%v: width=%d want=%d", d, w, strWidth(want))
		}
	}
}
