package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/x/ansi"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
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
		// Fast-path ranges and mixed content.
		"╭────╮│╰╯",
		"❮Enter❯ Play  ❮J/K❯ Move",
		"• — – … « » ° ± × ÷",
		"a\x1b[1;38;2;137;180;250m\uf0386 b\x1b[0mc",
		"\x1b[38;2;137;180;250mKind of Blue\x1b[0m · Miles Davis",
		"\x1b[1m",
		"\x1b[m",
		"\x1b[0K",
		"a\x1b[",
		"\x1bX",
		"\u00ada",
		"\u200bzero\u200dwidth",
		"\u25fd▢",
		"\u2795\u27b0",
		"éàüñ",
		"日本語テスト",
		"\uf02cc Library",
		"\x1b[1m\uf0386 console\x1b[0m",
	}
	for _, s := range cases {
		if got, want := strWidth(s), ansi.StringWidth(s); got != want {
			t.Errorf("strWidth(%q) = %d, want %d", s, got, want)
		}
	}
}

// TestNarrowSingleWidthRuneMatchesANSI exhaustively checks every rune the
// fast path accepts, both alone and adjacent to an ASCII letter (so any
// combining behaviour would show up as a mismatch).
func TestNarrowSingleWidthRuneMatchesANSI(t *testing.T) {
	ranges := [][2]rune{
		{0x00A0, 0x00FF},
		{0x2000, 0x206F},
		{0x2190, 0x21FF},
		{0x2300, 0x23FF},
		{0x2500, 0x25FF},
		{0x2600, 0x27FF},
		{0x2B00, 0x2BFF},
	}
	for _, rg := range ranges {
		for r := rg[0]; r <= rg[1]; r++ {
			if !narrowSingleWidthRune(r) {
				continue
			}
			rs := string(r)
			if got, want := strWidth(rs), ansi.StringWidth(rs); got != want {
				t.Errorf("strWidth(%U) = %d, want %d", r, got, want)
			}
			mix := "a" + rs + "b"
			if got, want := strWidth(mix), ansi.StringWidth(mix); got != want {
				t.Errorf("strWidth(%q) = %d, want %d", mix, got, want)
			}
		}
	}
	for r := rune(0xE000); r <= 0xF8FF; r++ {
		if !narrowSingleWidthRune(r) {
			continue
		}
		rs := string(r)
		if got, want := strWidth(rs), ansi.StringWidth(rs); got != want {
			t.Errorf("strWidth(%U) = %d, want %d", r, got, want)
		}
	}
	// Supplementary private-use planes (Nerd Font glyphs): checking every
	// rune would be slow, so verify a dense stride plus boundaries.
	for _, r := range []rune{0xF0000, 0xF0001, 0xF0386, 0xF8FFF, 0xFFFFD, 0x100000, 0x100001, 0x10FFFD} {
		if !narrowSingleWidthRune(r) {
			continue
		}
		rs := string(r)
		if got, want := strWidth(rs), ansi.StringWidth(rs); got != want {
			t.Errorf("strWidth(%U) = %d, want %d", r, got, want)
		}
		if got, want := strWidth("a"+rs+"b"), ansi.StringWidth("a"+rs+"b"); got != want {
			t.Errorf("strWidth(%q) = %d, want %d", "a"+rs+"b", got, want)
		}
	}
}

func TestStrWidthUnicodeFastPathAllocFree(t *testing.T) {
	allocs := testing.AllocsPerRun(100, func() {
		_ = strWidth("╭─\uf02cc Library\x1b[1;38;2;137;180;250m · Kind of Blue\x1b[0m")
	})
	if allocs != 0 {
		t.Errorf("unicode strWidth allocated %v times, want 0", allocs)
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

func TestOverlaysStayWithinNarrowTerminal(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	const w = 20
	prep := func(ovl overlay) *App {
		a := newGoldenApp(t)
		a.W, a.H = w, 24
		a.activeOvl = ovl
		switch ovl {
		case overlaySettings:
			a.musicDirInput.SetValue("/music")
		case overlayQueue:
			a.ids = []string{"t2"}
		case overlayAddToPlaylist:
			a.ovlPlaylists = []store.Playlist{{ID: "p1", Name: "P1"}}
		case overlayDeletePlaylist:
			a.playlists = []store.Playlist{{ID: "p1", Name: "P1"}}
		}
		return a
	}
	for _, ovl := range []overlay{overlayHelp, overlayInfo, overlaySettings, overlayQueue, overlayAddToPlaylist, overlayDeletePlaylist} {
		a := prep(ovl)
		out := auditANSI.ReplaceAllString(a.render(), "")
		for _, line := range strings.Split(out, "\n") {
			if line == "" {
				continue
			}
			if got := strWidth(line); got > w {
				t.Errorf("overlay %v line width %d exceeds terminal %d: %q", ovl, got, w, line)
				break
			}
		}
	}
}

func TestNarrowTerminalMainViewsDoNotPanicOrOverflow(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	layouts := []struct {
		name string
		prep func(a *App)
	}{
		{"local", func(a *App) {}},
		{"albums", func(a *App) { a.view = libraryViewAlbums; a.rebuildGroups() }},
		{"artists", func(a *App) { a.view = libraryViewArtists; a.rebuildGroups() }},
		{"playlist-list", func(a *App) {
			a.activeTab = tabPlaylist
			a.depth = playlistDepthList
			a.playlists = []store.Playlist{{ID: "p1", Name: "P1"}}
		}},
		{"playlist-tracks", func(a *App) {
			a.activeTab = tabPlaylist
			a.depth = playlistDepthTracks
			a.playlists = []store.Playlist{{ID: "p1", Name: "P1"}}
			a.plTracks = a.tracks
		}},
		{"fullscreen", func(a *App) { a.currentView = viewFullscreen }},
	}
	for w := 1; w <= 13; w++ {
		for _, layout := range layouts {
			func() {
				defer func() {
					if r := recover(); r != nil {
						t.Errorf("W=%d %s panicked: %v", w, layout.name, r)
					}
				}()
				a := newGoldenApp(t)
				a.W, a.H = w, 24
				layout.prep(a)
				out := auditANSI.ReplaceAllString(a.render(), "")
				for _, line := range strings.Split(out, "\n") {
					if got := strWidth(line); got > w {
						t.Errorf("W=%d %s line width %d exceeds terminal: %q", w, layout.name, got, line)
						break
					}
				}
			}()
		}
	}

	// Wide terminals are unaffected by the clipping guard.
	a := newGoldenApp(t)
	a.W, a.H = 100, 30
	out := auditANSI.ReplaceAllString(a.render(), "")
	maxW := 0
	for _, line := range strings.Split(out, "\n") {
		if got := strWidth(line); got > maxW {
			maxW = got
		}
	}
	if maxW != a.W {
		t.Fatalf("W=100 render width = %d, want %d", maxW, a.W)
	}
}

func TestTrackRightColumnExpandsForLongDurations(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	long := library.Track{ID: "t1", Path: "/m/1.flac", Title: "Long", Artist: "A", Album: "B", FileFormat: "FLAC", Duration: 100*60*1e9 + 5e9}
	a := testApp(
		library.Track{ID: "t0", Path: "/m/0.mp3", Title: "Short", Artist: "A", Album: "B", FileFormat: "MP3", Duration: 3 * 60 * 1e9},
		long,
	)
	a.W, a.H = 80, 30
	a.rightCollapsed = true
	const innerW = 78
	out := auditANSI.ReplaceAllString(a.renderSharedTrackList(a.localTrackListCtx(), innerW, 10), "")
	for _, line := range strings.Split(out, "\n") {
		if line == "" {
			continue
		}
		if got := strWidth(line); got != innerW+2 {
			t.Errorf("row width %d, want panel outer width %d: %q", got, innerW+2, line)
		}
	}
	if !strings.Contains(out, "FLAC 100:05") {
		t.Fatalf("long duration row missing its full right column:\n%s", out)
	}
	if got := a.tracks[0].Format() + " " + formatDuration(a.tracks[0].Duration); got != "MP3 03:00" {
		t.Fatalf("sanity right text = %q", got)
	}
	if a.trackRightColMaxW < 11 {
		t.Fatalf("trackRightColMaxW = %d, want >= 11", a.trackRightColMaxW)
	}

	// Libraries without long durations keep the original 10-column column.
	b := testApp(library.Track{ID: "s", Path: "/m/s.mp3", Title: "S", FileFormat: "MP3", Duration: 3 * 60 * 1e9})
	if w := b.trackRightColW(80, 2); w != 10 {
		t.Fatalf("normal trackRightColW = %d, want 10", w)
	}
}

func TestGroupListCountColumnExpandsForLongCounts(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	tracks := make([]library.Track, 100000)
	for i := range tracks {
		tracks[i] = library.Track{ID: "x", Path: "/m/x.mp3", Title: "T", Artist: "A", Album: "Big"}
	}
	a := testApp(tracks...)
	a.view = libraryViewAlbums
	a.rebuildGroups()
	a.W, a.H = 100, 30
	const innerW = 50
	out := auditANSI.ReplaceAllString(a.renderGroupList(innerW, 10), "")
	if !strings.Contains(out, "100000 tracks") {
		t.Fatalf("large group count is missing or wrapped:\n%s", out)
	}
	rows := 0
	for _, line := range strings.Split(out, "\n") {
		if !strings.Contains(line, "│") {
			continue
		}
		rows++
		if got := strWidth(line); got != innerW+2 {
			t.Errorf("row width %d, want panel outer width %d: %q", got, innerW+2, line)
		}
		if strings.Trim(strings.Trim(line, "│ "), " ") == "tracks" {
			t.Errorf("count text wrapped onto its own row: %q", line)
		}
	}
	if rows != 10 {
		t.Fatalf("panel rows = %d, want 10 (no wrapped extra row):\n%s", rows, out)
	}
}

func TestOverlaysStayWithinTerminalHeight(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	overlays := []overlay{
		overlayHelp, overlayInfo, overlaySettings, overlayQueue,
		overlayAddToPlaylist, overlayDeletePlaylist,
	}
	for _, h := range []int{1, 2, 3, 4, 5, 6, 8, 10, 12} {
		for _, ovl := range overlays {
			a := testApp(library.Track{ID: "t1", Title: "T"})
			a.W, a.H = 80, h
			a.activeOvl = ovl
			a.ids = []string{"t1"}
			a.ovlPlaylists = []store.Playlist{{ID: "p", Name: "P"}}
			func() {
				defer func() {
					if r := recover(); r != nil {
						t.Errorf("overlay=%v H=%d panicked: %v", ovl, h, r)
					}
				}()
				out := a.render()
				if got := len(strings.Split(out, "\n")); got > h {
					t.Errorf("overlay=%v H=%d rendered %d lines, exceeds terminal height", ovl, h, got)
				}
			}()
		}
	}
	// Generous heights are unchanged.
	a := newGoldenApp(t)
	a.W, a.H = 100, 30
	a.activeOvl = overlayQueue
	a.ids = []string{"t2"}
	if got := len(strings.Split(a.render(), "\n")); got != a.H {
		t.Errorf("H=30 queue overlay rendered %d lines, want %d", got, a.H)
	}
}

func TestLongInlineInputScrolls(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	long := "very long search query that exceeds the panel width by a lot and keeps going"
	a := testApp(library.Track{ID: "t1", Title: "One"})
	a.activeTab = tabLocal
	a.W, a.H = 100, 20
	a.handleKey(runeMsg("/"))
	for _, r := range long {
		a.handleKey(runeMsg(string(r)))
	}
	const innerW = 50
	out := auditANSI.ReplaceAllString(a.renderSharedTrackList(a.localTrackListCtx(), innerW, a.panelInnerH()), "")
	lines := strings.Split(out, "\n")
	if len(lines) < 2 {
		t.Fatal("missing search row")
	}
	row := strings.TrimSuffix(strings.TrimPrefix(lines[1], "│"), "│")
	if got := strWidth(row); got > innerW {
		t.Errorf("search row width = %d, want <= %d", got, innerW)
	}
	if strings.Contains(row, "very long") || !strings.Contains(row, "keeps") {
		t.Errorf("search row did not scroll toward the cursor tail: %q", row)
	}
	if got := strWidth(row); got > innerW {
		t.Errorf("search row content width = %d, want <= %d", got, innerW)
	}
	if a.searchInput.Width <= 0 {
		t.Errorf("searchInput.Width = %d, want > 0", a.searchInput.Width)
	}
}

func TestTrackDisplaySanitizesControlChars(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	a := testApp(
		library.Track{ID: "t1", Title: "Line1\nLine2", Artist: "Art\nist", Album: "Alb\tum", FileFormat: "MP3"},
		library.Track{ID: "t2", Title: "Plain", Artist: "C", Album: "D", FileFormat: "MP3"},
	)
	a.activeTab = tabLocal
	a.rightCollapsed = true
	a.W, a.H = 100, 20
	a.cursorPos = 1
	const innerW = 50
	out := auditANSI.ReplaceAllString(a.renderSharedTrackList(a.localTrackListCtx(), innerW, 12), "")
	for _, line := range strings.Split(out, "\n") {
		if !strings.Contains(line, "│") {
			continue
		}
		if got := strWidth(line); got != innerW+2 {
			t.Errorf("row width = %d, want panel outer width %d: %q", got, innerW+2, line)
		}
	}
	if !strings.Contains(out, "Line1 Line2") {
		t.Errorf("sanitized title missing from list:\n%s", out)
	}

	a.cursorPos = 0
	a.activeOvl = overlayInfo
	info := auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if !strings.Contains(info, "Line1 Line2") {
		t.Errorf("info overlay not sanitized:\n%s", info)
	}
	for _, line := range strings.Split(info, "\n") {
		if strWidth(line) > a.W {
			t.Errorf("info line width %d exceeds terminal %d", strWidth(line), a.W)
		}
	}

	b := newGoldenApp(t)
	b.W, b.H = 100, 30
	b.currentTrack = &library.Track{ID: "x", Title: "Line1\nLine2", Artist: "A", Album: "B"}
	b.syncMarquees()
	mini := auditANSI.ReplaceAllString(b.renderMiniPlayer(), "")
	if !strings.Contains(mini, "Line1 Line2") {
		t.Errorf("mini player title missing sanitized text:\n%s", mini)
	}
}

func TestTrackRightColWidthMatchesText(t *testing.T) {
	durations := []time.Duration{
		0, 59 * time.Second, 60 * time.Second, 9*time.Minute + 59*time.Second,
		10 * time.Minute, 59*time.Minute + 59*time.Second, 60 * time.Minute,
		99*time.Minute + 59*time.Second, 100 * time.Minute, 599*time.Minute + 59*time.Second,
		1000 * time.Minute, -5 * time.Second,
	}
	for _, format := range []string{"MP3", "FLAC", "WAV", ""} {
		for _, d := range durations {
			tr := library.Track{FileFormat: format, Duration: d}
			want := strWidth(trackRightColText(&tr))
			if got := trackRightColWidth(&tr); got != want {
				t.Errorf("trackRightColWidth(format=%q d=%v) = %d, want %d", format, d, got, want)
			}
		}
	}
	allocs := testing.AllocsPerRun(100, func() {
		tr := library.Track{FileFormat: "FLAC", Duration: 100 * time.Minute}
		_ = trackRightColWidth(&tr)
	})
	if allocs != 0 {
		t.Errorf("trackRightColWidth allocated %v times, want 0", allocs)
	}
}

func TestCountTextWidthMatchesSprintf(t *testing.T) {
	oldLang := ActiveLang()
	t.Cleanup(func() { SetLang(oldLang) })
	for _, lang := range []Lang{LangEN, LangZH} {
		SetLang(lang)
		tmpl := T("library_count")
		for _, n := range []int{0, 1, 9, 10, 99, 100, 999, 1000, 99999, 100000} {
			got, ok := countTextWidth(tmpl, n)
			if !ok {
				t.Fatalf("countTextWidth(%q) not supported", tmpl)
			}
			if want := strWidth(fmt.Sprintf(tmpl, n)); got != want {
				t.Errorf("lang=%v n=%d: countTextWidth = %d, want %d", lang, n, got, want)
			}
		}
	}
	if got, ok := countTextWidth("%d tracks", 1234); !ok || got != strWidth("1234 tracks") {
		t.Errorf("literal template: got (%d,%v), want (%d,true)", got, ok, strWidth("1234 tracks"))
	}
	for _, bad := range []string{"tracks", "%d of %d", "100% %d", "%s"} {
		if _, ok := countTextWidth(bad, 5); ok {
			t.Errorf("countTextWidth(%q) = true, want false", bad)
		}
	}
}

func TestGroupCountColumnWidthMatchesWidestGroup(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	tracks := make([]library.Track, 0, 120)
	for i := 0; i < 100; i++ {
		tracks = append(tracks, library.Track{ID: fmt.Sprintf("big-%d", i), Title: "T", Artist: "A", Album: "Big"})
	}
	for i := 0; i < 10; i++ {
		tracks = append(tracks, library.Track{ID: fmt.Sprintf("mid-%d", i), Title: "T", Artist: "A", Album: "Mid"})
	}
	for i := 0; i < 1; i++ {
		tracks = append(tracks, library.Track{ID: fmt.Sprintf("one-%d", i), Title: "T", Artist: "A", Album: "One"})
	}
	a := testApp(tracks...)
	a.activeTab = tabLocal
	a.view = libraryViewAlbums
	a.W, a.H = 100, 30
	out := auditANSI.ReplaceAllString(a.renderGroupList(60, 20), "")
	if !strings.Contains(out, "100 tracks") {
		t.Fatalf("group list missing widest count text:\n%s", out)
	}
	for _, line := range strings.Split(out, "\n") {
		if line == "" || strings.HasPrefix(line, "╭") || strings.HasPrefix(line, "╰") || strings.HasPrefix(line, "│") {
			continue
		}
		if got := strWidth(line); got > 50 {
			t.Errorf("group row width %d overflows inner width 50: %q", got, line)
		}
	}
}

func TestNarrowPanelsClipRightColumnsWithoutWrapping(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)

	// Track list + add-tracks panel with a long "FORMAT mm:ss" right column.
	long := library.Track{ID: "t1", Path: "/m/1.flac", Title: "Long", Artist: "A", Album: "B", FileFormat: "FLAC", Duration: 100*60*1e9 + 5e9}
	b := testApp(long)
	b.W, b.H = 60, 20
	for _, innerW := range []int{8, 10, 12, 16} {
		out := auditANSI.ReplaceAllString(b.renderSharedTrackList(b.localTrackListCtx(), innerW, 6), "")
		lines := strings.Split(out, "\n")
		if len(lines) != 8 {
			t.Fatalf("track list innerW=%d rendered %d lines, want 8 (row wrapped):\n%s", innerW, len(lines), out)
		}
		for _, line := range lines {
			if got := strWidth(line); got != innerW+2 {
				t.Errorf("track list innerW=%d line width %d, want %d: %q", innerW, got, innerW+2, line)
			}
		}
	}

	// Add-tracks panel.
	add := testApp(long)
	add.activeTab = tabPlaylist
	add.depth = playlistDepthTracks
	add.addingTracks = true
	add.addInput = textinput.New()
	add.addResults = selectTrackIndices(add.tracks, "", add.formatPref)
	add.plTracks = []library.Track{long}
	for _, innerW := range []int{8, 10, 12, 16} {
		out := auditANSI.ReplaceAllString(add.renderPlaylistAddPanel(innerW, 7), "")
		lines := strings.Split(out, "\n")
		if len(lines) != 9 {
			t.Fatalf("add panel innerW=%d rendered %d lines, want 9:\n%s", innerW, len(lines), out)
		}
		for _, line := range lines {
			if got := strWidth(line); got != innerW+2 {
				t.Errorf("add panel innerW=%d line width %d, want %d: %q", innerW, got, innerW+2, line)
			}
		}
	}

	// Group list with a big group count.
	big := make([]library.Track, 100000)
	for i := range big {
		big[i] = library.Track{ID: fmt.Sprintf("id-%d", i), Title: "T", Artist: "A", Album: "Big"}
	}
	g := testApp(big...)
	g.activeTab = tabLocal
	g.view = libraryViewAlbums
	g.rebuildGroups()
	for _, innerW := range []int{12, 16, 20} {
		out := auditANSI.ReplaceAllString(g.renderGroupList(innerW, 6), "")
		lines := strings.Split(out, "\n")
		if len(lines) != 8 {
			t.Fatalf("group list innerW=%d rendered %d lines, want 8 (count wrapped):\n%s", innerW, len(lines), out)
		}
		for _, line := range lines {
			if got := strWidth(line); got != innerW+2 {
				t.Errorf("group list innerW=%d line width %d, want %d: %q", innerW, got, innerW+2, line)
			}
		}
	}

	// Playlist list with a large track count.
	pl := testApp()
	pl.activeTab = tabPlaylist
	pl.depth = playlistDepthList
	pl.mqPlRow = NewMarquee("", marqueeSep)
	pl.playlists = []store.Playlist{{ID: "p1", Name: "A Very Long Playlist Name", TrackCount: 100000}}
	pl.refreshPlListMaxColW()
	pl.syncPlaylistRowMarquee()
	for _, innerW := range []int{12, 16, 20} {
		out := auditANSI.ReplaceAllString(pl.renderPlaylistListLevel(innerW, 6), "")
		lines := strings.Split(out, "\n")
		if len(lines) != 8 {
			t.Fatalf("playlist list innerW=%d rendered %d lines, want 8 (count wrapped):\n%s", innerW, len(lines), out)
		}
		for _, line := range lines {
			if got := strWidth(line); got != innerW+2 {
				t.Errorf("playlist list innerW=%d line width %d, want %d: %q", innerW, got, innerW+2, line)
			}
		}
	}
}
