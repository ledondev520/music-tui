package tui

import "strings"

// ── Mini lyrics panel ─────────────────────────────────────────────────────────

// renderMiniLyrics renders the right panel in lyrics mode.
// The cover art is replaced by a scrolling lyrics panel identical to the
// fullscreen lyrics panel (minus the "Lyrics" header), and the track info +
// controls are kept below it.
//
// Layout (inside border):
//
//	""                    ← blank line (top padding)
//	[lyrics scroll area]  ← fills available height
//	""                    ← blank line
//	title (Marquee+gradient)
//	artist · album
//	progress bar
//	time
//	""                    ← blank line
//	controls
//	""                    ← blank line (bottom padding)
func (a *App) renderMiniLyrics() string {
	innerW := a.miniPlayerW()
	innerH := a.panelInnerH()

	content := a.buildMiniLyricsContent(innerW, innerH)
	centered := centerBlock(content, innerW, innerH)
	return renderPanelBorder(centered, innerW, innerH)
}

func (a *App) buildMiniLyricsContent(w, h int) string {
	if a.currentTrack == nil {
		// Stopped state: no cover placeholder box — just text prompt.
		idle := joinVerticalCenter("",
			centerLines(T("no_track_selected"), w, subtext0, false),
			centerLines(T("press_enter_to_play"), w, overlay0, false))
		return centerBlock(idle, w, h)
	}

	// Fixed rows below the lyrics area:
	//   ""(1) + title(1) + meta(1) + ""(1) + bar(1) + time(1) + ""(1) + controls(1) + ""(1) = 9
	// One blank row above the lyrics area = 1 padding row.
	const belowRows = 9
	const topPadRows = 1
	lyricsH := h - belowRows - topPadRows
	if lyricsH < 1 {
		lyricsH = 1
	}

	// Lyrics area — same rendering as fullscreen, no header line.
	var lyricsContent string
	switch {
	case a.lyricsLoading:
		spinner := ansiStyled(lyricsLoadingText(), overlay1, "", false)
		lyricsContent = centerBlock(spinner, w, lyricsH)
	case len(a.lines) == 0:
		placeholder := ansiStyled(T("no_lyrics"), overlay1, "", false)
		lyricsContent = centerBlock(placeholder, w, lyricsH)
	default:
		lyricsContent = a.renderLyricsScroll(w, lyricsH)
	}

	// Track info
	titleAvail := w - 2
	var tb strings.Builder
	tb.Grow(titleAvail + 64)
	writeCenteredGradientText(&tb, a.mqTitle.FittedWindow(titleAvail), titleAvail)
	title := tb.String()

	metaAvail := w - 2
	var mb strings.Builder
	mb.Grow(metaAvail + 64)
	if !writeMarqueeCentered(&mb, a.mqMeta, metaAvail, 0, subtext0) {
		var lb strings.Builder
		a.mqMeta.WriteCentered(&lb, metaAvail)
		mb.WriteString(centerLines(lb.String(), 0, subtext0, false))
	}
	meta := mb.String()

	// Progress
	pos := a.framePlayback.position
	dur := a.framePlayback.duration
	pct := progressPct(pos, dur)
	a.progressBar.Width = w - 4
	var barBuilder strings.Builder
	barBuilder.Grow(w + 64)
	a.writeCenteredProgressBar(&barBuilder, w-4, w, pct)
	bar := barBuilder.String()
	var timeBuilder strings.Builder
	timeBuilder.Grow(w + 64)
	writeCenteredTimePair(&timeBuilder, pos, dur, w, overlay0)
	timeStr := timeBuilder.String()

	// Controls
	controls := a.buildControls(w)

	return joinVerticalCenter("",
		lyricsContent,
		"",
		title,
		meta,
		"",
		bar,
		timeStr,
		"",
		controls,
		"")
}
