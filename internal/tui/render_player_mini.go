package tui

import (
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/lonsty/music-tui/internal/audio"
)

// ── Mini player ───────────────────────────────────────────────────────────────

func (a *App) renderMiniPlayer() string {
	innerW := a.miniPlayerW()
	innerH := a.panelInnerH()

	content := a.buildMiniPlayerContent(innerW, innerH)
	centered := centerBlock(content, innerW, innerH)
	return renderPanelBorder(centered, innerW, innerH)
}

func (a *App) buildMiniPlayerContent(w, h int) string {
	// Stopped state: do NOT show the cover art placeholder box.
	// Just show the text prompt so the UI is clean and consistent.
	if a.currentTrack == nil {
		idle := joinVerticalCenter("",
			centerLines(T("no_track_selected"), w, subtext0, false),
			centerLines(T("press_enter_to_play"), w, overlay0, false))
		return centerBlock(idle, w, h)
	}

	// Fixed rows consumed by everything below the cover art:
	//   ""(1) + title(1) + meta(1) + ""(1) + div(1) + lyric(1) + div(1) +
	//   ""(1) + bar(1) + timeStr(1) + ""(1) + controls(1) = 12
	// One blank row above and below the cover box → +2 padding rows.
	const belowRows = 12
	const coverPad = 2
	coverAvailRows := h - belowRows - coverPad
	// Largest visual square: outerCols = outerRows*2, both dimensions constrained.
	// maxOuterCols is panel inner width minus 2 for a small horizontal margin.
	coverOuterRows := coverAvailRows
	if maxCols := (w - 2); coverOuterRows*2 > maxCols {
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

	div := dividerRow(w-2, surface1)

	// Track info — use Marquee for scrolling when text overflows.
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

	// Current lyric line — truncated to the panel width so a long line can
	// never stretch or misalign the mini player layout.
	lyricText := truncate(a.currentLyricPreview(), w)
	lyric := centerLines(lyricText, w, overlay1, false)

	// Progress
	pos := a.framePlayback.position
	dur := a.framePlayback.duration
	pct := progressPct(pos, dur)
	// -4 = charmbracelet/progress adds 1-col padding each side (-2)
	//      + lipgloss.Center wrapper adds 1 col each side (-2).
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

	return joinVerticalCenter(coverLine,
		"",
		title,
		meta,
		"",
		div,
		lyric,
		div,
		"",
		bar,
		timeStr,
		"",
		controls)
}

// currentLyricPreview returns the single lyric line shown in the mini player:
// the loading spinner text while fetching, the placeholder when there are no
// lyrics, the active line when one is highlighted, or the first line before
// the first timestamp (plain-text lyrics).  Callers truncate to the panel
// width before rendering.
func (a *App) currentLyricPreview() string {
	switch {
	case a.lyricsLoading:
		return lyricsLoadingText()
	case a.activeIdx >= 0 && a.activeIdx < len(a.lines):
		return a.lines[a.activeIdx].Text
	case len(a.lines) > 0:
		// Has lyrics but no active line yet (plain-text or before first stamp).
		return a.lines[0].Text
	default:
		return lyricsNoneText()
	}
}

func (a *App) buildControls(w int) string {
	state := a.framePlayback.state
	playIcon := iconPlay()
	if state == audio.StatePlaying {
		playIcon = iconPause()
	}

	modeIcon := ansiStyled(iconPlayMode(a.playMode), mauve, "", true)
	volIcon := iconVolumeOn()
	if a.volume == 0 {
		volIcon = iconVolumeMute()
	}
	volText := formatVolumePercent(a.volume)

	// Heart icon: filled when the current track is in Favorites, empty otherwise.
	// Only show when an icon is available (not empty in Plain mode).
	heartIcon := iconHeartEmpty()
	if a.isFavorite {
		heartIcon = ansiStyled(iconHeartFilled(), mauve, "", true)
	}

	// Build the control bar in one builder, centred inside w columns using
	// the same padding arithmetic as centerLines (left = (w - width) / 2).
	parts := [13]string{
		iconPrev(), "  ", playIcon, "  ", iconNext(), "    ",
		modeIcon, "  ", volIcon, " ", volText, "", "",
	}
	nParts := 11
	if heartIcon != "" {
		parts[11] = "    "
		parts[12] = heartIcon
		nParts = 13
	}
	textW := 0
	for _, p := range parts[:nParts] {
		textW += strWidth(p)
	}
	profile := lipgloss.ColorProfile().Name()
	if textW > w || (profile != "TrueColor" && profile != "Ascii") {
		// Fit/wrap and quantised-profile paths keep writeCenterLines.
		var line strings.Builder
		line.Grow(textW + 32)
		for _, p := range parts[:nParts] {
			line.WriteString(p)
		}
		return centerLines(line.String(), w, subtext1, false)
	}
	left := (w - textW) / 2
	right := w - textW - left
	var sb strings.Builder
	sb.Grow(w + 64)
	writeSpaces(&sb, left)
	if profile == "TrueColor" {
		writeStyledOpen(&sb, subtext1, "", false)
	}
	for _, p := range parts[:nParts] {
		sb.WriteString(p)
	}
	if profile == "TrueColor" {
		sb.WriteString("\x1b[0m")
	}
	writeSpaces(&sb, right)
	return sb.String()
}

// volumePercent maps the volume knob to the displayed 0-100 scale.
// 1.0 (unity gain) is 100%; the boost range above it is reported separately
// as a "+" marker rather than as a percentage over 100.
func volumePercent(v float64) int {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 100
	}
	return int(math.Round(v * 100))
}

// formatVolumePercent formats the volume knob for the control bar: 0-100
// percent, or "100%+" when the boost range above unity gain is engaged.
func formatVolumePercent(v float64) string {
	if v > 1.0 {
		return "100%+"
	}
	pct := volumePercent(v)
	var buf [8]byte
	var n int
	switch {
	case pct >= 100:
		buf[0], buf[1], buf[2] = '1', '0', '0'
		n = 3
	case pct >= 10:
		buf[0], buf[1] = byte('0'+pct/10), byte('0'+pct%10)
		n = 2
	default:
		buf[0] = byte('0' + pct)
		n = 1
	}
	buf[n] = '%'
	return string(buf[:n+1])
}
