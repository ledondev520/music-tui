package tui

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

func TestStrWidthMatchesANSI(t *testing.T) {
	cases := []string{
		"",
		"hello",
		"01:23 / 04:56",
		"FLAC 04:56",
		"世界",
		"Blue in Green · 器乐",
		"🎵 Hits 🇨🇳",
		"\x1b[31mred\x1b[0m",
		"a\tb",
		"line\nbreak",
		"\x7fdel",
		"mix ASCII 中文 and 🎶",
	}
	for _, s := range cases {
		if got, want := strWidth(s), ansi.StringWidth(s); got != want {
			t.Errorf("strWidth(%q) = %d, want %d", s, got, want)
		}
	}
}

func TestStrWidthASCIIFastPathAllocFree(t *testing.T) {
	allocs := testing.AllocsPerRun(100, func() {
		_ = strWidth("FLAC 04:56  Library  1/5 tracks")
	})
	if allocs != 0 {
		t.Errorf("ASCII strWidth allocated %v times, want 0", allocs)
	}
}

func TestSettingsDirValueKeepsTailWithoutBreakingUTF8(t *testing.T) {
	a := newGoldenApp(t)
	a.W, a.H = 80, 24
	a.activeOvl = overlaySettings
	a.settingsActive = settingsFieldMusicDir
	a.settingsEditing = false

	dirs := []string{
		"/Users/music/Albums/Very/Long/Path/That/Exceeds/The/Input/Width",
		"/音乐/专辑/一生所爱/大话西游之大圣娶亲原声带/超长目录名称",
		"/music/🎵/👨‍👩‍👧/very/long/emoji/path",
		"/short",
		"/a",
	}
	for _, dir := range dirs {
		a.musicDirInput.SetValue(dir)
		out := a.renderSettingsOverlay()
		if !utf8.ValidString(out) {
			t.Errorf("dir %q produced invalid UTF-8", dir)
		}
		if strings.Contains(out, "\ufffd") {
			t.Errorf("dir %q produced replacement char", dir)
		}
	}
}

func TestFullscreenNarrowTerminalStaysWithinWidth(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	for _, w := range []int{20, 30, 40, 47} {
		a := newGoldenApp(t)
		a.W, a.H = w, 24
		a.currentView = viewFullscreen
		if a.fullLyricsVisible() {
			t.Errorf("W=%d full lyrics should be hidden below combined minimum", w)
		}
		out := auditANSI.ReplaceAllString(a.renderFullscreen(), "")
		for _, line := range strings.Split(out, "\n") {
			if line == "" {
				continue
			}
			if got := strWidth(line); got > w {
				t.Errorf("W=%d fullscreen line width %d exceeds terminal: %q", w, got, line)
			}
		}
	}

	// Wide terminal keeps both panels side by side.
	a := newGoldenApp(t)
	a.W, a.H = 120, 30
	a.currentView = viewFullscreen
	if !a.fullLyricsVisible() {
		t.Fatal("W=120 should show both fullscreen panels")
	}
	if a.fullPlayerOuterW() <= 0 || a.fullLyricsOuterW() <= 0 {
		t.Fatalf("panel widths = %d/%d, want positive", a.fullPlayerOuterW(), a.fullLyricsOuterW())
	}
}
