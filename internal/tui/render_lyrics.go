package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/lonsty/music-tui/internal/lyrics"
)

// ── Lyric line decoration constants ──────────────────────────────────────────

// lyricsLoadingText returns the status text shown while a lyrics fetch is in
// flight.  The text is localised via T() so it reflects the active language.
func lyricsLoadingText() string { return iconWithSpace(iconSpinner()) + T("lyrics_loading") }

// lyricsNoneText returns the placeholder shown in the mini player when no
// lyrics are available.  Icon prefix is always kept for visual consistency.
func lyricsNoneText() string {
	ic := iconWithSpace(iconLyrics())
	label := T("no_lyrics")
	if ic == "" {
		return label
	}
	var sb strings.Builder
	sb.Grow(len(ic) + len(label))
	sb.WriteString(ic)
	sb.WriteString(label)
	return sb.String()
}

// writeNoLyricsPreview appends the centred "no lyrics" placeholder row to sb,
// matching writeCenterLines(sb, truncate(lyricsNoneText(), w), w, fg, false)
// for TrueColor and Ascii profiles when the text fits within w.  It returns
// false when the caller must use the generic path.
func writeNoLyricsPreview(sb *strings.Builder, w int, fg string) bool {
	profile := lipgloss.ColorProfile().Name()
	if profile != "TrueColor" && profile != "Ascii" {
		return false
	}
	icon := iconLyrics()
	label := T("no_lyrics")
	iconW := 0
	if icon != "" {
		iconW = strWidth(icon) + 1
	}
	labelW := strWidth(label)
	textW := iconW + labelW
	if w > 0 && textW > w {
		return false
	}
	target := w
	if target < textW {
		target = textW
	}
	left := (target - textW) / 2
	right := target - textW - left
	if left > 0 {
		writeSpaces(sb, left)
	}
	styled := profile == "TrueColor" && fg != ""
	if styled {
		writeStyledOpen(sb, fg, "", false)
	}
	if icon != "" {
		sb.WriteString(icon)
		sb.WriteByte(' ')
	}
	sb.WriteString(label)
	if styled {
		sb.WriteString("\x1b[0m")
	}
	if right > 0 {
		writeSpaces(sb, right)
	}
	return true
}

// lyricRuleMargin is the number of blank columns between the panel edge and
// the outermost ─ character of the active/cursor line decoration.
const lyricRuleMargin = 4

// lyricRuleGap is the number of space characters between the innermost ─
// and the lyric text on each side.
const lyricRuleGap = 1

func maxLineWidth(lines []lyrics.Line) int {
	maxW := 0
	for _, l := range lines {
		if tw := strWidth(l.Text); tw > maxW {
			maxW = tw
		}
	}
	return maxW
}

func (a *App) renderLyricsScroll(w, h int) string {
	lines := a.lines
	active := a.activeIdx
	total := len(lines)

	// Plain-text (unsynchronised) lyrics: no highlight, top-to-bottom display.
	if !a.synced {
		return a.renderLyricsPlain(w, h)
	}

	// Widest line, computed once when the lyrics load.  The fallback keeps
	// tests and any direct assignment of a.lines working.
	maxTextW := a.maxTextW
	if maxTextW == 0 && total > 0 {
		maxTextW = maxLineWidth(lines)
		a.maxTextW = maxTextW
	}

	// Determine the line that sits at the centre of the visible window.
	//   browseCenterIdx >= 0  → browse mode: cursor is pinned to that line
	//   browseCenterIdx == -1 → follow mode: centre follows activeIdx
	isBrowsing := a.browseCenterIdx >= 0
	var centerIdx int
	if isBrowsing {
		centerIdx = a.browseCenterIdx // absolute, never moves on its own
	} else {
		// Follow-playback: use -1 before the first timed line so lyrics
		// wait below the centre line.
		if active < 0 {
			centerIdx = -1
		} else {
			centerIdx = active
		}
	}

	centerRow := h / 2
	profile := lipgloss.ColorProfile().Name()
	var sb strings.Builder
	if h > 0 {
		sb.Grow(h*(w+16) + 64)
	}

	for row := 0; row < h; row++ {
		idx := centerIdx + (row - centerRow)
		dist := absInt(row - centerRow)

		if idx < 0 || idx >= total {
			writeLyricLineCentered(&sb, "", w, dist, false)
			sb.WriteByte('\n')
			continue
		}

		raw := lines[idx].Text
		textW := strWidth(raw)
		text := raw
		if w > 0 && textW > w {
			text = truncate(raw, w)
			textW = strWidth(text)
		}

		switch {
		case idx == centerIdx && !isBrowsing && active >= 0:
			// Follow mode, centre == playing line: full decoration.
			writeActiveLyricLineW(&sb, text, textW, w, maxTextW)

		case idx == centerIdx && isBrowsing && idx == active:
			// Browse mode, cursor happens to be on the playing line: same deco.
			writeActiveLyricLineW(&sb, text, textW, w, maxTextW)

		case idx == centerIdx && isBrowsing:
			// Browse mode, cursor on a non-playing line: neutral style + deco.
			writeBrowseCursorLineW(&sb, text, textW, w, maxTextW)

		case isBrowsing && active >= 0 && idx == active:
			// Browse mode, playing line is off-centre: mauve highlight, no deco.
			writeStyledCenteredLineProfile(&sb, text, textW, w, mauve, true, profile)
			sb.WriteByte('\n')
			continue

		default:
			colour, bold := lyricColourForDistance(dist, false)
			writeStyledCenteredLineProfile(&sb, text, textW, w, colour, bold, profile)
			sb.WriteByte('\n')
			continue
		}

		sb.WriteByte('\n')
	}

	return strings.TrimRight(sb.String(), "\n")
}

// renderLyricsPlain renders unsynchronised (plain-text) lyrics with automatic
// progress-based scrolling.
//
// The scroll is driven by the playback position such that the centre row of
// the panel tracks the current line index proportionally to progress:
//
//	middleIdx = int(progress × (total - 1))
//	offset    = clamp(middleIdx - h/2, 0, max(0, total - h))
//
// This means:
//   - At progress=0 the first line is near the top.
//   - At progress=1 the last line is at the centre of the panel, with the
//     rows below it already visible — there is no "last line arrives late"
//     problem because the tail content appears before the track ends.
//
// When total ≤ h the content fits without scrolling (offset=0).
// All lines are rendered in subtext0 (medium brightness).
func (a *App) renderLyricsPlain(w, h int) string {
	lines := a.lines
	total := len(lines)

	offset := 0
	if total > h {
		pos := a.framePlayback.position
		dur := a.framePlayback.duration
		if dur > 0 {
			progress := float64(pos) / float64(dur)
			if progress > 1 {
				progress = 1
			}
			// Middle row of the panel tracks the current line.
			middleIdx := int(progress * float64(total-1))
			offset = middleIdx - h/2
			// Clamp to valid window.
			maxOffset := total - h
			if offset > maxOffset {
				offset = maxOffset
			}
			if offset < 0 {
				offset = 0
			}
		}
	}

	var sb strings.Builder
	if h > 0 {
		sb.Grow(h*(w+16) + 64)
	}
	profile := lipgloss.ColorProfile().Name()
	fast := (profile == "TrueColor" || profile == "Ascii") && w > 0
	for row := 0; row < h; row++ {
		idx := offset + row
		text := ""
		if idx < total {
			text = lines[idx].Text
		}
		if !fast || strings.ContainsAny(text, "\n\t\r") {
			writeCenterLines(&sb, truncate(text, w), w, subtext0, false)
			sb.WriteByte('\n')
			continue
		}
		line := ""
		tw := 0
		if text != "" {
			line = text
			tw = strWidth(text)
			if tw > w {
				line = truncate(text, w)
				tw = strWidth(line)
			}
		}
		left := (w - tw) / 2
		right := w - tw - left
		writeSpaces(&sb, left)
		if profile == "TrueColor" {
			writeStyledOpen(&sb, subtext0, "", false)
			sb.WriteString(line)
			sb.WriteString("\x1b[0m")
		} else {
			sb.WriteString(line)
		}
		writeSpaces(&sb, right)
		sb.WriteByte('\n')
	}

	return strings.TrimRight(sb.String(), "\n")
}

// lyricColourForDistance returns the foreground colour and bold flag for a
// lyric line that is dist rows away from the active line:
//   - dist == 0, isActive == true:  mauve + Bold (playing line)
//   - dist == 0, isActive == false: mauve (blank/padding row at centre)
//   - dist >= 1: fading gradient, clamped at dist==9
//
// Gradient: subtext1(1-2) → subtext0(3-4) → overlay2(5-6) → overlay1(7-8) → overlay0(9+).
func lyricColourForDistance(dist int, isActive bool) (colour string, bold bool) {
	if dist == 0 {
		return mauve, isActive
	}
	switch {
	case dist <= 2:
		return subtext1, false
	case dist <= 4:
		return subtext0, false
	case dist <= 6:
		return overlay2, false
	case dist <= 8:
		return overlay1, false
	}
	return overlay0, false
}

// lyricLineCentered centres a single lyric line in w columns at the given
// distance from the active line, matching the former
// lipgloss Style.Foreground(colour).Align(Center).Width(w).Render(text).
func lyricLineCentered(text string, w, dist int, isActive bool) string {
	colour, bold := lyricColourForDistance(dist, isActive)
	return centerLines(text, w, colour, bold)
}

// writeLyricLineCentered appends the centred lyric row for a non-active line
// to sb, matching writeCenterLines(sb, text, w, colour, bold) for TrueColor
// and Ascii single-line text that fits w.
func writeLyricLineCentered(sb *strings.Builder, text string, w, dist int, isActive bool) {
	colour, bold := lyricColourForDistance(dist, isActive)
	writeStyledCenteredLine(sb, text, w, colour, bold)
}

// writeStyledText appends s wrapped with the fg/bold style, matching
// sb.WriteString(ansiStyled(s, fg, "", bold)) on TrueColor, Ascii and
// quantised profiles.  TrueColor and Ascii segments are emitted directly.
func writeStyledText(sb *strings.Builder, fg string, bold bool, s string) {
	if fg == "" && !bold {
		sb.WriteString(s)
		return
	}
	switch lipgloss.ColorProfile().Name() {
	case "TrueColor":
		writeStyledOpen(sb, fg, "", bold)
		sb.WriteString(s)
		sb.WriteString("\x1b[0m")
	case "Ascii":
		sb.WriteString(s)
	default:
		sb.WriteString(ansiStyled(s, fg, "", bold))
	}
}

// writeStyledCenteredLine appends a single line styled with colour/bold and
// centred in w columns, matching writeCenterLines(sb, text, w, colour, bold)
// for TrueColor and Ascii text that fits w.
func writeStyledCenteredLine(sb *strings.Builder, text string, w int, colour string, bold bool) {
	writeStyledCenteredLineW(sb, text, 0, w, colour, bold)
}

// writeStyledCenteredLineW is writeStyledCenteredLine with an optional
// pre-measured display width textW (0 = measure here).
func writeStyledCenteredLineW(sb *strings.Builder, text string, textW, w int, colour string, bold bool) {
	writeStyledCenteredLineProfile(sb, text, textW, w, colour, bold, lipgloss.ColorProfile().Name())
}

// writeStyledCenteredLineProfile is writeStyledCenteredLineW with the
// active lipgloss colour profile name resolved once by the caller.
func writeStyledCenteredLineProfile(sb *strings.Builder, text string, textW, w int, colour string, bold bool, profile string) {
	if profile != "TrueColor" && profile != "Ascii" {
		writeCenterLines(sb, text, w, colour, bold)
		return
	}
	if strings.ContainsAny(text, "\n\t\r") {
		writeCenterLines(sb, text, w, colour, bold)
		return
	}
	lw := textW
	if lw == 0 {
		lw = strWidth(text)
	}
	if w > 0 && lw > w {
		writeCenterLines(sb, text, w, colour, bold)
		return
	}
	target := w
	if target < lw {
		target = lw
	}
	left := (target - lw) / 2
	right := target - lw - left
	if left > 0 {
		writeSpaces(sb, left)
	}
	styled := profile == "TrueColor" && (colour != "" || bold)
	if styled {
		writeStyledOpen(sb, colour, "", bold)
		sb.WriteString(text)
		sb.WriteString("\x1b[0m")
	} else {
		sb.WriteString(text)
	}
	if right > 0 {
		writeSpaces(sb, right)
	}
}

// renderActiveLyricLine renders the currently playing lyric line framed by a
// pair of horizontal rules with a smooth per-character colour gradient:
//
//	overlay0 ─ overlay1 ─ overlay2 ─ subtext0  text  subtext0 ─ overlay2 ─ overlay1 ─ overlay0
//	(dim outer)                       (bright)        (bright)                        (dim outer)
//
// The gradient is computed by gradientText so every ─ character gets its own
// interpolated colour — no visible colour bands.
//
// Layout:
//   - margin: lyricRuleMargin (4) columns between panel edge and outermost ─.
//   - fixed rule width: derived from maxTextW so the rule length never
//     changes as different (shorter) lines become active.
//   - gap: lyricRuleGap (1) space between innermost ─ and text on each side.
//   - short text is centred within the maxTextW slot via equal padding.
func renderActiveLyricLine(text string, w, maxTextW int) string {
	var sb strings.Builder
	writeActiveLyricLine(&sb, text, w, maxTextW)
	return sb.String()
}

// writeActiveLyricLine appends renderActiveLyricLine's output to sb.
func writeActiveLyricLine(sb *strings.Builder, text string, w, maxTextW int) {
	writeActiveLyricLineW(sb, text, 0, w, maxTextW)
}

// writeActiveLyricLineW is writeActiveLyricLine with an optional
// pre-measured display width textW (0 = measure here).
func writeActiveLyricLineW(sb *strings.Builder, text string, textW, w, maxTextW int) {
	if textW == 0 {
		textW = strWidth(text)
	}

	// Clamp the slot width to the panel's available width so an overlong
	// lyric line cannot drive the rule length negative or overflow the row.
	if maxAvail := w - 2*lyricRuleMargin - 2*lyricRuleGap; maxTextW > maxAvail {
		maxTextW = maxAvail
	}
	if maxTextW < textW {
		// Callers truncate text to w, but the decoration margins are wider
		// than w in very narrow panels; keep the padding arithmetic valid.
		maxTextW = textW
	}

	ruleLen := (w - 2*lyricRuleMargin - 2*lyricRuleGap - maxTextW) / 2
	if ruleLen < 2 {
		// Not enough room for the decorative rules — centre the text only.
		writeCenterLines(sb, text, w, mauve, true)
		return
	}

	// Centre short text within maxTextW.
	padTotal := maxTextW - textW
	padL := padTotal / 2
	padR := padTotal - padL

	// Use a Builder to avoid creating multiple intermediate strings.
	contentW := 2*lyricRuleMargin + 2*ruleLen + 2*lyricRuleGap + maxTextW
	outerPad := 0
	if contentW < w {
		outerPad = w - contentW
	}
	sb.Grow(sb.Len() + w + 2*ruleLen*32 + 64)
	if outerPad > 0 {
		writeSpaces(sb, outerPad/2)
	}
	writeSpaces(sb, lyricRuleMargin)
	writeGradientRule(sb, ruleLen, lyricRuleStopsLeft[:])
	writeSpaces(sb, lyricRuleGap+padL)
	writeStyledText(sb, mauve, true, text)
	writeSpaces(sb, padR+lyricRuleGap)
	writeGradientRule(sb, ruleLen, lyricRuleStopsRight[:])
	writeSpaces(sb, lyricRuleMargin)
	if outerPad > 0 {
		writeSpaces(sb, outerPad-outerPad/2)
	}
	// contentW > w cannot occur here: ruleLen = (w - overhead - maxTextW)/2 uses
	// integer floor division, so 2*ruleLen ≤ w - overhead - maxTextW, giving
	// contentW ≤ w.  The case is therefore unreachable and needs no fallback.
}

// renderBrowseCursorLine renders the lyric line at the browse cursor position
// when it is NOT the currently playing line.
//
//	 (U+F144 nf-fa-play) — rendered in overlay1 via styleBorder.
//	                        The whole left decoration is lyricBrowseDecW (4) cols:
//	                        space(1) + icon(1) + space(1) + space(1).
//	──  — gradient rule with same colour stops as renderActiveLyricLine
//	      (overlay0→overlay1→overlay2→subtext0), but no mauve endpoint.
//	text — text (#CDD6F4, bright white), bold — clearly readable but not "playing".
//
// Note: styleIcon is defined for colour but its Render argument is empty ("");
// the icon character (U+F144) is embedded in styleLyricBrowseBorder.Render(" <icon>").
// Nerd Font glyph width is assumed to be 1 terminal cell.
//
// maxTextW fixes the rule width to the widest lyric line.
func renderBrowseCursorLine(lyric string, w, maxTextW int) string {
	var sb strings.Builder
	writeBrowseCursorLine(&sb, lyric, w, maxTextW)
	return sb.String()
}

// writeBrowseCursorLine appends renderBrowseCursorLine's output to sb.
func writeBrowseCursorLine(sb *strings.Builder, lyric string, w, maxTextW int) {
	writeBrowseCursorLineW(sb, lyric, 0, w, maxTextW)
}

// writeBrowseCursorLineW is writeBrowseCursorLine with an optional
// pre-measured display width lyricW (0 = measure here).
func writeBrowseCursorLineW(sb *strings.Builder, lyric string, lyricW, w, maxTextW int) {
	if lyricW == 0 {
		lyricW = strWidth(lyric)
	}

	// Left decoration replaces the left margin: space + icon + space + space.
	// Its width depends on the active icon set.
	ic := iconBrowseCursor()
	decW := 1 + strWidth(ic) + 2

	// Available width after the left decoration for the rule+text block.
	// We reuse the same rule-length formula as renderActiveLyricLine so
	// the horizontal rules are the same width as the playback line.
	if maxAvail := w - 2*lyricRuleMargin - 2*lyricRuleGap; maxTextW > maxAvail {
		maxTextW = maxAvail
	}
	if maxTextW < lyricW {
		maxTextW = lyricW
	}
	ruleLen := (w - 2*lyricRuleMargin - 2*lyricRuleGap - maxTextW) / 2

	if ruleLen < 2 || w-decW < 4 {
		// Not enough room for the decorative rules — centre the text only.
		writeCenterLines(sb, lyric, w, text, true)
		return
	}

	padTotal := maxTextW - lyricW
	padL := padTotal / 2
	padR := padTotal - padL

	// lineW = leftDec(lyricBrowseDecW) + leftRule(ruleLen) + gap(lyricRuleGap)
	//       + maxTextW(text+padding) + gap(lyricRuleGap) + rightRule(ruleLen)
	//       + rightMargin(lyricRuleMargin).
	// padL+padR = maxTextW - lyricW is already folded into maxTextW.
	lineW := decW + 2*ruleLen + 2*lyricRuleGap + maxTextW + lyricRuleMargin
	outerPad := 0
	if lineW < w {
		outerPad = w - lineW
	}
	sb.Grow(sb.Len() + w + 2*ruleLen*32 + 64)
	if outerPad > 0 {
		writeSpaces(sb, outerPad/2)
	}
	writeStyledText(sb, overlay1, false, " "+ic)
	sb.WriteString("  ")
	writeGradientRule(sb, ruleLen, lyricRuleStopsLeft[:])
	writeSpaces(sb, lyricRuleGap+padL)
	writeStyledText(sb, text, true, lyric)
	writeSpaces(sb, padR+lyricRuleGap)
	writeGradientRule(sb, ruleLen, lyricRuleStopsRight[:])
	writeSpaces(sb, lyricRuleMargin)
	if outerPad > 0 {
		writeSpaces(sb, outerPad-outerPad/2)
	}
	// lineW > w is unreachable for the same reason as renderActiveLyricLine.
}
