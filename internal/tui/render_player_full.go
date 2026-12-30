package tui

import (
	"strings"
)

// ── Fullscreen player ─────────────────────────────────────────────────────────

func (a *App) renderFullscreen() string {
	left := a.renderFullPlayer()
	body := left
	if a.fullLyricsVisible() {
		right := a.renderFullLyrics()
		body = joinHorizontalTop(left, right)
	}
	status := a.renderStatusBar()
	return strings.Repeat("\n", topPad) +
		joinVerticalLeft(body, status)
}

func (a *App) renderFullPlayer() string {
	innerW := a.fullPlayerInnerW()
	innerH := a.fullBodyH()

	var content string
	if a.currentTrack == nil {
		content = centerBlock(centerLines(T("no_track_selected"), innerW, subtext0, false), innerW, innerH)
	} else {
		content = a.buildFullPlayerContent(innerW, innerH)
	}

	return renderPanelBorder(content, innerW, innerH)
}

func (a *App) buildFullPlayerContent(w, h int) string {
	// Fixed rows consumed by everything below the cover art:
	//   ""(1) + title(1) + artist(1) + album(1) + ""(1) +
	//   barLine(1) + timeLine(1) + ""(1) + controls(1) = 9
	// One blank row above and below the cover box → +2 padding rows.
	const belowRows = 9
	const coverPad = 2
	coverAvailRows := h - belowRows - coverPad
	// Largest visual square: outerCols = outerRows*2, both dimensions constrained.
	coverOuterRows := coverAvailRows
	if maxCols := (w - 4); coverOuterRows*2 > maxCols {
		coverOuterRows = maxCols / 2
	}
	if coverOuterRows < coverMinSize {
		coverOuterRows = coverMinSize
	}
	coverOuterCols := coverOuterRows * 2

	cover := a.getCoverArt(coverOuterCols, coverOuterRows)
	var coverBuilder strings.Builder
	writeCenteredBlock(&coverBuilder, cover, w)
	coverLine := coverBuilder.String()

	// Track info lines — Marquee scrolling for overflow.
	avail := w - 2
	if avail < 0 {
		avail = 0
	}
	// Title with gradient.
	var tb strings.Builder
	tb.Grow(avail + 64)
	writeCenteredGradientText(&tb, a.mqTitle.FittedWindow(avail), avail)
	title := tb.String()
	var lb strings.Builder
	lb.Grow(w + 64)
	if !writeMarqueeCentered(&lb, a.mqArtist, avail, w, subtext0) {
		var rb strings.Builder
		a.mqArtist.WriteCentered(&rb, avail)
		lb.WriteString(centerLines(rb.String(), w, subtext0, false))
	}
	artist := lb.String()
	lb.Reset()
	if !writeMarqueeCentered(&lb, a.mqAlbum, avail, w, overlay1) {
		var rb strings.Builder
		a.mqAlbum.WriteCentered(&rb, avail)
		lb.WriteString(centerLines(rb.String(), w, overlay1, false))
	}
	album := lb.String()

	// Progress bar + time (single line each)
	pos := a.framePlayback.position
	dur := a.framePlayback.duration
	pct := progressPct(pos, dur)
	// -6 = same as mini player (-4) plus the fullscreen player panel has 1 extra col
	//      of interior padding on each side compared to the mini panel (-2 more).
	a.progressBar.Width = w - 6
	if a.progressBar.Width < 0 {
		a.progressBar.Width = 0
	}
	var barBuilder strings.Builder
	barBuilder.Grow(w + 64)
	a.writeCenteredProgressBar(&barBuilder, a.progressBar.Width, w, pct)
	barLine := barBuilder.String()
	var timeBuilder strings.Builder
	timeBuilder.Grow(w + 64)
	writeCenteredTimePair(&timeBuilder, pos, dur, w, overlay0)
	timeLine := timeBuilder.String()

	// Controls
	controls := a.buildControls(w)

	// Stack without any hardcoded blank lines — Place will centre the block.
	block := joinVerticalCenter(coverLine,
		"",
		title,
		artist,
		album,
		"",
		barLine,
		timeLine,
		"",
		controls)

	return centerBlock(block, w, h)
}

func (a *App) renderFullLyrics() string {
	innerW := a.fullLyricsW()
	innerH := a.fullBodyH()

	const headerLines = 2
	lyricsH := innerH - headerLines
	if lyricsH < 1 {
		lyricsH = 1
	}

	var lyricsContent string
	switch {
	case a.lyricsLoading:
		spinner := ansiStyled(lyricsLoadingText(), overlay1, "", false)
		lyricsContent = centerBlock(spinner, innerW, lyricsH)
	case len(a.lines) == 0:
		placeholder := joinVerticalCenter( // lyricsNoneText() includes the icon prefix; strip it for the fullscreen
			// placeholder since the panel header already shows the lyrics icon.
			ansiStyled(T("no_lyrics"), overlay1, "", false),
			"",
			ansiStyled(T("lyrics_hint_lrc"), overlay0, "", false))
		lyricsContent = centerBlock(placeholder, innerW, lyricsH)
	default:
		lyricsContent = a.renderLyricsScroll(innerW, lyricsH)
	}

	var content strings.Builder
	content.Grow(len(lyricsContent) + innerW + 128)
	writeStyled(&content, lavender, "", true, iconWithSpace(iconLyrics()), T("lyrics_panel_title"))
	content.WriteByte('\n')
	content.WriteString(panelDividerRow(innerW))
	content.WriteByte('\n')
	content.WriteString(lyricsContent)
	return renderPanelBorder(content.String(), innerW, innerH)
}

// renderLyricsScroll renders the lyric lines with the active line fixed at the
// vertical centre of the panel.  Lines above and below fade out as they move
// away from the centre, creating a "spotlight" effect.
//
// Layout (h rows, centerRow = h/2 integer division):
// For odd h, there is one more row below centre than above.
//
//	row 0          → lines[active - centerRow]   (dimmed)
//	…
//	row centerRow  → lines[active]               (highlighted, mauve+bold)
//	…
//	row h-1        → lines[active + (h-1-centerRow)] (dimmed)
//
// Rows that map to out-of-range indices are rendered as blank lines in the
// most dimmed colour so the panel always fills its allocated height.
//
// When active < 0 (plain-text / unsynchronised lyrics) the function delegates
// to renderLyricsPlain which shows lines top-to-bottom without any highlight.
// maxLineWidth returns the widest line in display columns.
