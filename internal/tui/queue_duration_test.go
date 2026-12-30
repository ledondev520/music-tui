package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/library"
)

func durationTestApp() *App {
	a := &App{
		W: 100, H: 30,
		PlaybackState: PlaybackState{volume: 0.8},
		LyricsState:   LyricsState{activeIdx: -1, prevActiveIdx: -1, browseCenterIdx: -1},
	}
	a.tracks = []library.Track{
		{ID: "a", Title: "Short", Artist: "Art", Duration: 65 * time.Second},
		{ID: "b", Title: "Long", Artist: "Art", Duration: 5*time.Minute + 2*time.Second},
		{ID: "z", Title: "Unknown", Artist: "Art", Duration: 0},
	}
	a.ids = []string{"a", "b", "missing", "z"}
	a.rebuildTrackPos()
	return a
}

func TestFormatQueueTotalDuration(t *testing.T) {
	cases := []struct {
		d    time.Duration
		want string
	}{
		{0, ""},
		{-time.Second, ""},
		{59 * time.Second, "00:59"},
		{65 * time.Second, "01:05"},
		{9*time.Minute + 20*time.Second, "09:20"},
		{time.Hour, "1:00:00"},
		{time.Hour + 2*time.Minute + 3*time.Second, "1:02:03"},
		{10*time.Hour + 59*time.Minute + 59*time.Second, "10:59:59"},
	}
	for _, tc := range cases {
		if got := formatQueueTotalDuration(tc.d); got != tc.want {
			t.Errorf("formatQueueTotalDuration(%v) = %q, want %q", tc.d, got, tc.want)
		}
	}
}

func TestQueueOverlayShowsRowDurationsAndTotal(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() { SetLang(oldLang); setIconSet(oldIcons) })
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	lipgloss.SetColorProfile(termenv.Ascii)

	a := durationTestApp()
	out := a.renderQueueOverlay()
	if !strings.Contains(out, "01:05") {
		t.Fatalf("queue overlay missing 01:05 row duration:\n%s", out)
	}
	if !strings.Contains(out, "05:02") {
		t.Fatalf("queue overlay missing 05:02 row duration:\n%s", out)
	}
	if !strings.Contains(out, "Total 06:07") {
		t.Fatalf("queue overlay missing total duration (01:05 + 05:02 = 6:07):\n%s", out)
	}
	// Missing and zero-duration rows still render their text without a time.
	lines := strings.Split(out, "\n")
	var shortLine, missingLine, unknownLine string
	for _, ln := range lines {
		switch {
		case strings.Contains(ln, "Short"):
			shortLine = ln
		case strings.Contains(ln, T("queue_missing_track")):
			missingLine = ln
		case strings.Contains(ln, "Unknown"):
			unknownLine = ln
		}
	}
	if strWidth(shortLine) != strWidth(missingLine) || strWidth(shortLine) != strWidth(unknownLine) {
		t.Fatalf("rows not aligned:\n short=%q\nmissing=%q\nunknown=%q", shortLine, missingLine, unknownLine)
	}
}

func TestQueueOverlayDropsDurationColumnOnNarrowWidth(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() { SetLang(oldLang); setIconSet(oldIcons) })
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	lipgloss.SetColorProfile(termenv.Ascii)

	a := durationTestApp()
	a.W = 30
	out := a.renderQueueOverlay()
	if strings.Contains(out, "05:02") {
		t.Fatalf("narrow queue overlay kept duration column:\n%s", out)
	}
	if !strings.Contains(out, "Short") {
		t.Fatalf("narrow queue overlay dropped title text:\n%s", out)
	}
	// Title row also drops the total when it does not fit.
	if strings.Contains(out, "Total") {
		t.Fatalf("narrow queue overlay kept total duration:\n%s", out)
	}
	for _, ln := range strings.Split(out, "\n") {
		if strWidth(ln) > a.W {
			t.Fatalf("line exceeds terminal width %d: %q", a.W, ln)
		}
	}
}

func TestQueueOverlayKeepsFilterChipWithTotal(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() { SetLang(oldLang); setIconSet(oldIcons) })
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	a := durationTestApp()
	a.W = 120
	a.qQuery = "short"
	a.qFiltered = []int{0}
	out := a.renderQueueOverlay()
	if !strings.Contains(out, "short") {
		t.Fatalf("filter chip missing:\n%s", out)
	}
	if !strings.Contains(out, "Total 06:07") {
		t.Fatalf("total duration missing in filtered view:\n%s", out)
	}
}

func TestQueueOverlayNoDurationKeepsLegacyLayout(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() { SetLang(oldLang); setIconSet(oldIcons) })
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	lipgloss.SetColorProfile(termenv.Ascii)
	a := &App{W: 100, H: 30}
	a.tracks = []library.Track{{ID: "a", Title: "Plain", Artist: "Art"}}
	a.ids = []string{"a"}
	a.rebuildTrackPos()
	out := a.renderQueueOverlay()
	if strings.Contains(out, "Total") {
		t.Fatalf("zero-duration queue showed a total:\n%s", out)
	}
	// Row layout matches the pre-duration format: "  1  Plain · Art" padded.
	for _, ln := range strings.Split(out, "\n") {
		if strings.Contains(ln, "Plain") {
			if !strings.Contains(ln, "Plain · Art") {
				t.Fatalf("plain queue row changed: %q", ln)
			}
		}
	}
}

func TestDurationTextWidthMatchesFormatDuration(t *testing.T) {
	for _, d := range []time.Duration{
		-time.Second, 0, time.Second, 59 * time.Second, 60 * time.Second,
		9*time.Minute + 59*time.Second, 10 * time.Minute, 59*time.Minute + 59*time.Second,
		100 * time.Minute, 999*time.Minute + 59*time.Second, 1000 * time.Minute,
		10 * time.Hour,
	} {
		want := strWidth(formatDuration(d))
		if got := durationTextWidth(d); got != want {
			t.Errorf("durationTextWidth(%v) = %d, want %d (formatDuration=%q)", d, got, want, formatDuration(d))
		}
	}
}

func TestQueueOverlayDurationMatchesFormatDuration(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() { SetLang(oldLang); setIconSet(oldIcons) })
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	lipgloss.SetColorProfile(termenv.Ascii)

	a := durationTestApp()
	a.tracks[0].Duration = 100*time.Minute + 5*time.Second // 100:05 (3-digit minutes)
	a.tracks[1].Duration = 59 * time.Second                // 00:59
	out := a.renderQueueOverlay()
	for _, want := range []string{formatDuration(a.tracks[0].Duration), formatDuration(a.tracks[1].Duration)} {
		if !strings.Contains(out, want) {
			t.Fatalf("queue overlay missing %q:\n%s", want, out)
		}
	}
}
