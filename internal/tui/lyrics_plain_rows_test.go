package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/lyrics"
)

func legacyRenderLyricsPlain(a *App, w, h int) string {
	lines := a.lines
	total := len(lines)
	var sb strings.Builder
	if h > 0 {
		sb.Grow(h*(w+16) + 64)
	}
	for row := 0; row < h; row++ {
		idx := row
		if idx < total {
			writeCenterLines(&sb, truncate(lines[idx].Text, w), w, subtext0, false)
		} else {
			writeCenterLines(&sb, "", w, subtext0, false)
		}
		sb.WriteByte('\n')
	}
	return strings.TrimRight(sb.String(), "\n")
}

func TestRenderLyricsPlainDirectMatchesLegacy(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.Ascii, termenv.ANSI256, termenv.ANSI} {
		lipgloss.SetColorProfile(prof)
		for _, texts := range [][]string{
			{},
			{"short"},
			{"a much longer lyric line that overflows the panel width", "second"},
			{"中文歌词 line", "another"},
		} {
			a := &App{LyricsState: LyricsState{activeIdx: -1, prevActiveIdx: -1, browseCenterIdx: -1}}
			a.framePlayback = playbackFrame{position: time.Second, duration: time.Minute}
			for _, tx := range texts {
				a.lines = append(a.lines, lyrics.Line{Text: tx})
			}
			for _, w := range []int{4, 10, 24, 40} {
				for _, h := range []int{1, 3, 6} {
					// Render with len(lines) <= h so offset is 0 and comparable.
					al := len(a.lines)
					if al > h {
						continue
					}
					got := a.renderLyricsPlain(w, h)
					want := legacyRenderLyricsPlain(a, w, h)
					if got != want {
						t.Fatalf("%s w=%d h=%d:\n got %q\nwant %q", prof.Name(), w, h, got, want)
					}
				}
			}
		}
	}
}
