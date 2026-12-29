package tui

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/lyrics"
)

func testImageBytes(t *testing.T, w, h int, format string) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if (x+y)%2 == 0 {
				img.SetRGBA(x, y, color.RGBA{R: 200, G: 50, B: 20, A: 255})
			} else {
				img.SetRGBA(x, y, color.RGBA{R: 20, G: 200, B: 220, A: 255})
			}
		}
	}
	var buf bytes.Buffer
	var err error
	switch format {
	case "png":
		err = png.Encode(&buf, img)
	case "jpeg":
		err = jpeg.Encode(&buf, img, nil)
	case "gif":
		err = gif.Encode(&buf, img, nil)
	default:
		t.Fatalf("unknown format %q", format)
	}
	if err != nil {
		t.Fatalf("encode %s: %v", format, err)
	}
	return buf.Bytes()
}

func TestRenderCoverArtRendersHalfBlocks(t *testing.T) {
	data := testImageBytes(t, 8, 8, "png")
	out := renderCoverArt(data, 20, 10)
	if out == "" {
		t.Fatal("renderCoverArt returned empty for a valid PNG")
	}
	if !strings.Contains(out, "▀") {
		t.Error("renderCoverArt output does not contain half-block characters")
	}
	lines := strings.Split(out, "\n")
	if len(lines) > 10 {
		t.Errorf("rendered %d lines, want <= maxH (10)", len(lines))
	}
	for i, line := range lines {
		plain := auditANSI.ReplaceAllString(line, "")
		if w := strWidth(plain); w != 20 {
			t.Errorf("line %d width = %d, want maxW 20", i, w)
		}
	}
}

func TestRenderCoverArtCentersWideAndTallImages(t *testing.T) {
	wide := testImageBytes(t, 16, 4, "jpeg")
	out := renderCoverArt(wide, 20, 10)
	if out == "" {
		t.Fatal("wide image rendered empty")
	}
	lines := strings.Split(out, "\n")
	if len(lines) > 10 {
		t.Fatalf("wide image lines = %d, want <= 10", len(lines))
	}

	tall := testImageBytes(t, 4, 16, "gif")
	out = renderCoverArt(tall, 20, 10)
	if out == "" {
		t.Fatal("tall image rendered empty")
	}
	if got := len(strings.Split(out, "\n")); got != 10 {
		t.Errorf("tall image lines = %d, want 10", got)
	}
}

func TestRenderCoverArtRejectsInvalidInput(t *testing.T) {
	if got := renderCoverArt(nil, 20, 10); got != "" {
		t.Errorf("nil data = %q, want empty", got)
	}
	if got := renderCoverArt([]byte("not an image"), 20, 10); got != "" {
		t.Errorf("garbage data = %q, want empty", got)
	}
	valid := testImageBytes(t, 4, 4, "png")
	if got := renderCoverArt(valid, 3, 10); got != "" {
		t.Errorf("maxW 3 = %q, want empty", got)
	}
	if got := renderCoverArt(valid, 20, 1); got != "" {
		t.Errorf("maxH 1 = %q, want empty", got)
	}
}

func TestRenderMiniLyricsStates(t *testing.T) {
	a := newGoldenApp(t)
	a.rightMode = rightPanelLyrics
	a.W, a.H = 100, 30

	// Loading state.
	a.lyricsLoading = true
	out := a.renderMiniLyrics()
	if !strings.Contains(auditANSI.ReplaceAllString(out, ""), T("lyrics_loading")) {
		t.Error("loading state missing loading text")
	}

	// No lyrics state.
	a.lyricsLoading = false
	a.lines = nil
	out = a.renderMiniLyrics()
	if !strings.Contains(auditANSI.ReplaceAllString(out, ""), T("no_lyrics")) {
		t.Error("empty lyrics state missing placeholder")
	}

	// Synced lyrics state.
	a.lines = goldenLyrics()
	a.synced = true
	a.activeIdx = 1
	out = a.renderMiniLyrics()
	plain := auditANSI.ReplaceAllString(out, "")
	if !strings.Contains(plain, "Second line") {
		t.Error("synced lyrics render missing active line")
	}

	// Idle state without a current track.
	a.currentTrack = nil
	out = a.renderMiniLyrics()
	if !strings.Contains(auditANSI.ReplaceAllString(out, ""), T("no_track_selected")) {
		t.Error("idle state missing no-track prompt")
	}
}

func TestRenderLyricsPlainScrollsWithProgress(t *testing.T) {
	lines := make([]lyrics.Line, 10)
	for i := range lines {
		lines[i] = lyrics.Line{Text: string(rune('A'+i)) + " line"}
	}
	a := &App{LyricsState: LyricsState{lines: lines, synced: false}}
	a.framePlayback = playbackFrame{position: 0, duration: 100 * time.Second}
	top := auditANSI.ReplaceAllString(a.renderLyricsPlain(30, 4), "")
	if !strings.Contains(top, "A line") {
		t.Errorf("progress 0 should start at first line, got:\n%s", top)
	}

	a.framePlayback = playbackFrame{position: 90 * time.Second, duration: 100 * time.Second}
	bottom := auditANSI.ReplaceAllString(a.renderLyricsPlain(30, 4), "")
	if bottom == top {
		t.Error("plain lyrics did not scroll with playback progress")
	}
	if strings.Contains(bottom, "A line") {
		t.Error("scrolled view still shows the first line")
	}

	// Short lyrics that fit: no scrolling and exactly h rows rendered.
	short := &App{LyricsState: LyricsState{lines: lines[:2], synced: false}}
	short.framePlayback = playbackFrame{position: 50 * time.Second, duration: 100 * time.Second}
	out := auditANSI.ReplaceAllString(short.renderLyricsPlain(30, 5), "")
	if len(strings.Split(out, "\n")) != 5 {
		t.Errorf("short plain lyrics line count = %d, want 5", len(strings.Split(out, "\n")))
	}
	if !strings.Contains(out, "A line") {
		t.Error("short plain lyrics should not scroll away the first line")
	}
}

func TestMiniPlayerTruncatesLongLyricLine(t *testing.T) {
	a := newGoldenApp(t)
	a.W, a.H = 100, 30
	a.lines = []lyrics.Line{{Time: time.Second, Text: strings.Repeat("超长歌词", 80)}}
	a.synced = true
	a.activeIdx = 0

	panelW := a.miniPlayerW()
	out := a.renderMiniPlayer()
	plain := auditANSI.ReplaceAllString(out, "")
	for _, line := range strings.Split(plain, "\n") {
		if w := strWidth(line); w > panelW+2 {
			t.Fatalf("line width %d exceeds panel width %d:\n%s", w, panelW+2, line)
		}
	}
	if !strings.Contains(plain, "…") {
		t.Fatal("long lyric line was not truncated with ellipsis")
	}

	// Short lines are unchanged.
	a.lines = []lyrics.Line{{Time: time.Second, Text: "short line"}}
	plain = auditANSI.ReplaceAllString(a.renderMiniPlayer(), "")
	if !strings.Contains(plain, "short line") {
		t.Fatal("short lyric line missing from mini player")
	}
}

func TestLyricDecorationClampsOverlongLineWidth(t *testing.T) {
	long := strings.Repeat("超长歌词", 80)
	for _, w := range []int{60, 40} {
		active := auditANSI.ReplaceAllString(renderActiveLyricLine(truncate(long, w), w, strWidth(long)), "")
		if got := strWidth(active); got > w {
			t.Errorf("active decoration width w=%d = %d, want <= w", w, got)
		}
		browse := auditANSI.ReplaceAllString(renderBrowseCursorLine(truncate(long, w), w, strWidth(long)), "")
		if got := strWidth(browse); got > w {
			t.Errorf("browse decoration width w=%d = %d, want <= w", w, got)
		}
	}

	// Normal short lines keep their decorative rules.
	out := auditANSI.ReplaceAllString(renderActiveLyricLine("short line", 60, 20), "")
	if !strings.Contains(out, "─") {
		t.Fatalf("short line lost decorative rules: %q", out)
	}
	if got := strWidth(out); got != 60 {
		t.Fatalf("short line width = %d, want 60", got)
	}
}
