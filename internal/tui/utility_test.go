package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestWrapTextBoundaries(t *testing.T) {
	if got := wrapText("hello", 0); len(got) != 1 || got[0] != "hello" {
		t.Errorf("maxW<=0 = %v, want [hello]", got)
	}
	if got := wrapText("short", 10); len(got) != 1 || got[0] != "short" {
		t.Errorf("fitting text = %v, want [short]", got)
	}

	lines := wrapText("/a/b/c/d/e/f/g/h/i/j", 5)
	for _, l := range lines {
		if w := strWidth(l); w > 5 {
			t.Errorf("line %q width %d exceeds 5", l, w)
		}
	}
	if len(lines) < 2 {
		t.Errorf("long path not wrapped: %v", lines)
	}
	// Prefer breaking at '/' when available.
	if !strings.HasSuffix(lines[0], "/") {
		t.Errorf("first line %q should break after '/', got %v", lines[0], lines)
	}

	// Wide characters are never split across lines.
	cjk := wrapText("一二三四五六七八", 4)
	for _, l := range cjk {
		if w := strWidth(l); w > 4 {
			t.Errorf("cjk line %q width %d exceeds 4", l, w)
		}
	}
	if len(cjk) < 2 {
		t.Errorf("cjk not wrapped: %v", cjk)
	}
	for _, l := range cjk {
		if w := strWidth(l); w > 4 || w%2 != 0 {
			t.Errorf("cjk line %q width %d, want even <= 4", l, w)
		}
	}

	// A single cluster wider than maxW still makes progress.
	wide := wrapText("界界", 1)
	if len(wide) == 0 {
		t.Error("wrapText with single wide cluster returned nothing")
	}

	// Soft breaks land after spaces; leading spaces of the next line are trimmed.
	trimmed := wrapText("abc def ghi", 4)
	if len(trimmed) != 3 || strings.TrimSpace(trimmed[0]) != "abc" || trimmed[1] != "def " {
		t.Errorf("soft-break split = %v, want [abc_ def_ ghi]", trimmed)
	}
}

func TestFormatPreferenceLabelsAndKeys(t *testing.T) {
	old := ActiveLang()
	t.Cleanup(func() { SetLang(old) })
	SetLang(LangEN)

	cases := []struct {
		pref formatPreference
		key  string
	}{
		{formatPrefAll, "all"},
		{formatPrefLosslessFirst, "lossless_first"},
		{formatPrefLosslessOnly, "lossless_only"},
		{formatPrefMP3Only, "mp3_only"},
	}
	for _, tc := range cases {
		if got := formatPrefKey(tc.pref); got != tc.key {
			t.Errorf("formatPrefKey(%v) = %q, want %q", tc.pref, got, tc.key)
		}
		if got := parseFormatPref(tc.key); got != tc.pref {
			t.Errorf("parseFormatPref(%q) = %v, want %v", tc.key, got, tc.pref)
		}
		if label := formatPrefLabel(tc.pref); label == "" {
			t.Errorf("formatPrefLabel(%v) empty", tc.pref)
		}
	}
	if got := parseFormatPref("unknown"); got != formatPrefAll {
		t.Errorf("parseFormatPref(unknown) = %v, want all", got)
	}
	if got := parseFormatPref(""); got != formatPrefAll {
		t.Errorf("parseFormatPref(empty) = %v, want all", got)
	}
}

func TestIconSetParseAndLabel(t *testing.T) {
	old := ActiveLang()
	t.Cleanup(func() { SetLang(old) })
	SetLang(LangEN)

	for _, set := range []iconSet{iconSetNerdFont, iconSetEmoji, iconSetPlain} {
		key := iconSetKey(set)
		if got := parseIconSet(key); got != set {
			t.Errorf("parseIconSet(%q) = %v, want %v", key, got, set)
		}
		if label := iconSetDisplayLabel(set); label == "" {
			t.Errorf("iconSetDisplayLabel(%v) empty", set)
		}
	}
	if got := parseIconSet("bogus"); got != iconSetNerdFont {
		t.Errorf("parseIconSet(bogus) = %v, want nerd font default", got)
	}
}

func TestRightPanelModeRoundTrip(t *testing.T) {
	if parseRightPanelMode(rightPanelModeKey(rightPanelPlayer)) != rightPanelPlayer {
		t.Error("player mode round-trip failed")
	}
	if parseRightPanelMode(rightPanelModeKey(rightPanelLyrics)) != rightPanelLyrics {
		t.Error("lyrics mode round-trip failed")
	}
	if parseRightPanelMode("bogus") != rightPanelPlayer {
		t.Error("unknown right panel mode should default to player")
	}
}

func TestFormatDurationAndProgress(t *testing.T) {
	cases := []struct {
		d    time.Duration
		want string
	}{
		{-time.Second, "00:00"},
		{0, "00:00"},
		{59 * time.Second, "00:59"},
		{time.Minute, "01:00"},
		{5*time.Minute + 30*time.Second, "05:30"},
	}
	for _, tc := range cases {
		if got := formatDuration(tc.d); got != tc.want {
			t.Errorf("formatDuration(%v) = %q, want %q", tc.d, got, tc.want)
		}
	}

	if got := progressPct(10, 0); got != 0 {
		t.Errorf("progressPct with zero duration = %v, want 0", got)
	}
	if got := progressPct(5, 10); got != 0.5 {
		t.Errorf("progressPct(5,10) = %v, want 0.5", got)
	}
	if got := progressPct(20, 10); got != 1 {
		t.Errorf("progressPct(20,10) = %v, want clamp 1", got)
	}
}

func TestVisibleWindowBounds(t *testing.T) {
	cases := []struct {
		cursor, total, rows int
		start, end          int
	}{
		{0, 0, 5, 0, 0},
		{0, 3, 0, 0, 0},
		{0, 10, 3, 0, 3},
		{5, 10, 3, 4, 7},
		{9, 10, 3, 7, 10},
		{2, 2, 5, 0, 2},
	}
	for _, tc := range cases {
		start, end := visibleWindow(tc.cursor, tc.total, tc.rows)
		if start != tc.start || end != tc.end {
			t.Errorf("visibleWindow(%d,%d,%d) = [%d,%d), want [%d,%d)",
				tc.cursor, tc.total, tc.rows, start, end, tc.start, tc.end)
		}
	}
}

func TestColorHelpers(t *testing.T) {
	if got := clampU8(-1); got != 0 {
		t.Errorf("clampU8(-1) = %d, want 0", got)
	}
	if got := clampU8(2); got != 255 {
		t.Errorf("clampU8(2) = %d, want 255", got)
	}
	if got := clampU8(0.5); got < 126 || got > 128 {
		t.Errorf("clampU8(0.5) = %d, want ~127", got)
	}

	white := parseHexStop("not-a-colour")
	if white.r != 1 || white.g != 1 || white.b != 1 {
		t.Errorf("parseHexStop(bad) = %+v, want white", white)
	}
	red := parseHexStop("#FF0000")
	if red.r != 1 || red.g != 0 || red.b != 0 {
		t.Errorf("parseHexStop(#FF0000) = %+v", red)
	}

	stops := []rgbStop{{r: 0}, {r: 1}}
	if got := interpolateStops(stops, 0); got.r != 0 {
		t.Errorf("interpolateStops(0) = %+v, want 0", got)
	}
	if got := interpolateStops(stops, 1); got.r != 1 {
		t.Errorf("interpolateStops(1) = %+v, want 1", got)
	}
	if got := interpolateStops(stops, 0.5); got.r != 0.5 {
		t.Errorf("interpolateStops(0.5) = %+v, want 0.5", got)
	}
}

func TestFormatDurationMatchesSprintf(t *testing.T) {
	for _, sec := range []int{-5, 0, 1, 59, 60, 61, 599, 3599, 3600, 359999, 1234567} {
		d := time.Duration(sec) * time.Second
		got := formatDuration(d)
		clamped := d
		if clamped < 0 {
			clamped = 0
		}
		t2 := int(clamped.Seconds())
		want := fmt.Sprintf("%02d:%02d", t2/60, t2%60)
		if got != want {
			t.Errorf("formatDuration(%v) = %q, want %q", d, got, want)
		}
	}
}
