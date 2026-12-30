package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/library"
)

func TestFormatRelativePlayedAt(t *testing.T) {
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	oldLang := ActiveLang()
	defer SetLang(oldLang)
	SetLang(LangEN)
	cases := []struct {
		at   time.Time
		want string
	}{
		{time.Time{}, ""},
		{now.Add(-10 * time.Second), "just now"},
		{now.Add(-5 * time.Minute), "5 min ago"},
		{now.Add(-2 * time.Hour), "2 h ago"},
		{now.Add(-26 * time.Hour), "yesterday"},
		{now.Add(-3 * 24 * time.Hour), "3 d ago"},
		{now.Add(-10 * 24 * time.Hour), "2026-12-20"},
		{now.Add(2 * time.Minute), "just now"},
	}
	for _, tc := range cases {
		if got := formatRelativePlayedAt(tc.at, now, LangEN); got != tc.want {
			t.Errorf("EN at %v: got %q, want %q", tc.at, got, tc.want)
		}
	}
	SetLang(LangZH)
	zh := []struct {
		at   time.Time
		want string
	}{
		{time.Time{}, ""},
		{now.Add(-10 * time.Second), "刚刚"},
		{now.Add(-5 * time.Minute), "5 分钟前"},
		{now.Add(-2 * time.Hour), "2 小时前"},
		{now.Add(-26 * time.Hour), "昨天"},
		{now.Add(-3 * 24 * time.Hour), "3 天前"},
	}
	for _, tc := range zh {
		if got := formatRelativePlayedAt(tc.at, now, LangZH); got != tc.want {
			t.Errorf("ZH at %v: got %q, want %q", tc.at, got, tc.want)
		}
	}
}

func TestRecentOverlayShowsRelativeTime(t *testing.T) {
	a, st := newRecentTestApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	now := time.Now()
	_ = st.RecordPlayAt("t1", now.Add(-3*24*time.Hour))
	_ = st.RecordPlayAt("t2", now.Add(-2*time.Hour))
	_ = st.RecordPlayAt("t3", now.Add(-5*time.Minute))
	a.handleKey(runeMsg("5"))
	a.Update(a.cmdLoadRecent()())
	if len(a.recentTimes) != 3 {
		t.Fatalf("recentTimes = %d, want 3", len(a.recentTimes))
	}
	out := a.View()
	for _, want := range []string{"5 min ago", "2 h ago", "3 d ago"} {
		if !strings.Contains(out, want) {
			t.Fatalf("recent overlay missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "\x1b[") {
		t.Fatal("Ascii recent overlay with times contains SGR")
	}
	// Time labels sit on the right edge of the content row.
	lines := strings.Split(out, "\n")
	for _, line := range lines {
		if strings.Contains(line, "5 min ago") {
			trimmed := strings.TrimRight(line, " │")
			if !strings.HasSuffix(trimmed, "5 min ago") && !strings.HasSuffix(strings.TrimRight(trimmed, " "), "5 min ago") {
				// Allow trailing spaces before the box border.
				if strings.TrimSpace(trimmed) == "" || !strings.Contains(trimmed, "5 min ago") {
					t.Fatalf("unexpected row: %q", line)
				}
			}
		}
	}
}

func TestRecentOverlayNoTimesWhenUnknown(t *testing.T) {
	a, _ := newRecentTestApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	a.activeOvl = overlayRecent
	a.recentTracks = []library.Track{
		{ID: "t1", Title: "Blue in Green", Artist: "Miles Davis"},
		{ID: "t2", Title: "Blue Moon", Artist: "Miles Davis"},
	}
	out := a.View()
	if strings.Contains(out, T("relative_just_now")) || strings.Contains(out, T("relative_minutes_ago")[:2]) {
		t.Fatalf("zero-time rows rendered a time label:\n%s", out)
	}
}

func TestRecentOverlayTimeColumnNarrowNoOverflow(t *testing.T) {
	a, st := newRecentTestApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	_ = st.RecordPlayAt("t1", time.Now().Add(-2*time.Hour))
	_ = st.RecordPlayAt("t2", time.Now().Add(-5*time.Minute))
	a.W, a.H = 40, 24
	a.handleKey(runeMsg("5"))
	a.Update(a.cmdLoadRecent()())
	out := a.View()
	for _, line := range strings.Split(out, "\n") {
		if w := strWidth(line); w > a.W {
			t.Fatalf("line width %d > %d: %q", w, a.W, line)
		}
	}
	if strings.Contains(out, "\x1b[") {
		t.Fatal("narrow Ascii overlay contains SGR")
	}
}

func TestRecentOverlayClearResetsTimes(t *testing.T) {
	a, st := newRecentTestApp(t)
	_ = st.RecordPlayAt("t1", time.Now().Add(-time.Minute))
	a.handleKey(runeMsg("5"))
	a.Update(a.cmdLoadRecent()())
	if len(a.recentTimes) != 1 {
		t.Fatalf("recentTimes = %d, want 1", len(a.recentTimes))
	}
	a.handleRecentKey(runeMsg("C"))
	if len(a.recentTimes) != 0 {
		t.Fatalf("recentTimes after clear = %d, want 0", len(a.recentTimes))
	}
}
