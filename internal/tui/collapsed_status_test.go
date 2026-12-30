package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/library"
)

func legacyCollapsedPlayStatus(a *App, availW int) string {
	if availW < 1 || a.currentTrack == nil {
		return ""
	}
	pos := a.framePlayback.position
	dur := a.framePlayback.duration
	timeStr := formatDurationSlash(pos, dur)
	const timeGap = 1
	timeW := strWidth(timeStr) + timeGap
	titleNatW := strWidth(a.mqTitle.text)
	artistNatW := strWidth(a.mqArtist.text)
	const sep = " · "
	const sepW = 3
	modeRune := iconPlayMode(a.playMode)
	modeStr := ansiStyled(modeRune, mauve, "", true)
	modeCols := strWidth(modeRune)
	const modeGap = 1
	modeW := modeCols + modeGap
	textNatW := titleNatW
	if artistNatW > 0 {
		textNatW += sepW + artistNatW
	}
	renderBlock := func(textAvail int) string {
		if textAvail <= 0 {
			return ""
		}
		if titleNatW+sepW+artistNatW <= textAvail {
			if artistNatW > 0 {
				return ansiStyled(a.mqTitle.text, blue, "", true) +
					ansiStyled(sep+a.mqArtist.text, overlay0, "", false)
			}
			return ansiStyled(a.mqTitle.text, blue, "", true)
		}
		if titleNatW <= textAvail {
			return ansiStyled(a.mqTitle.text, blue, "", true)
		}
		tStr := a.mqTitle.Render(textAvail)
		return ansiStyled(strings.TrimRight(tStr, " "), blue, "", true)
	}
	if availW-modeW-timeW >= textNatW {
		return modeStr + " " + renderBlock(availW-modeW-timeW) +
			" " + ansiStyled(timeStr, overlay0, "", false)
	}
	if availW-modeW >= textNatW {
		return modeStr + " " + renderBlock(availW-modeW)
	}
	if availW-modeW >= 1 {
		return modeStr + " " + renderBlock(availW-modeW)
	}
	if availW >= modeCols {
		return modeStr
	}
	return ""
}

func TestCollapsedPlayStatusDirectMatchesLegacy(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })

	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.Ascii, termenv.ANSI256, termenv.ANSI} {
		lipgloss.SetColorProfile(prof)
		for _, tc := range []struct {
			name   string
			title  string
			artist string
			avail  int
		}{
			{"full", "Song", "Artist", 60},
			{"short-title", "Song", "Artist", 20},
			{"long-title", "A very long song title that overflows", "Artist", 12},
			{"tiny", "Song", "Artist", 3},
			{"zero", "Song", "Artist", 0},
		} {
			a := &App{
				mqTitle:  NewMarquee(tc.title, marqueeSep),
				mqArtist: NewMarquee(tc.artist, marqueeSep),
			}
			tr := library.Track{ID: "t", Title: tc.title}
			a.currentTrack = &tr
			a.framePlayback = playbackFrame{position: 12 * time.Second, duration: 3 * time.Minute}
			got := a.buildCollapsedPlayStatus(tc.avail)
			want := legacyCollapsedPlayStatus(a, tc.avail)
			if got != want {
				t.Fatalf("%s %s avail=%d:\n got %q\nwant %q", prof.Name(), tc.name, tc.avail, got, want)
			}
		}
	}
}
