package tui

import (
	"fmt"
	"strings"
)

// renderSharedTrackList renders a track-list panel using the supplied
// TrackListContext.  It produces the full bordered panel (header + divider +
// rows) at the given dimensions and is the single source of truth for track-
// list rendering shared between the Local and Playlist tabs.
func (a *App) renderSharedTrackList(ctx TrackListContext, innerW, innerH int) string {
	if innerW < 1 {
		innerW = 1
	}
	if innerH < 1 {
		innerH = 1
	}
	var sb strings.Builder

	// ── Header ───────────────────────────────────────────────────────────────
	searchActive := ctx.ShowSearchBar && a.activeOvl == overlaySearch
	if searchActive {
		// Search mode: replace the title line with the search input and the
		// registry-generated input footer. Size the input so long queries
		// scroll horizontally with the cursor visible instead of being
		// clipped from the right.
		prompt := ansiStyled(iconSearch()+" ", yellow, "", true)
		a.syncSearchInputWidth(innerW)
		sb.WriteString(clipToWidth(prompt+a.searchInput.View(), innerW) + "\n")
		sb.WriteString(clipToWidth(a.renderFooterChips(scopeInputSearch), innerW) + "\n")
	} else {
		title := ctx.HeaderTitle()

		// Track count annotation.
		total := ctx.Count()
		var countText string
		playPos := -1
		if a.currentTrack != nil {
			playPos = ctx.PlayingPos(a.currentTrack.ID)
		}
		if playPos >= 0 {
			countText = fmt.Sprintf("  "+T("library_count_playing"), playPos+1, total)
		} else {
			countText = fmt.Sprintf("  "+T("library_count"), total)
		}
		count := ansiStyled(countText, overlay0, "", false)

		// Active search filter: keep it visible after the input closes so the
		// shortened list is never unexplained.
		var filterChip string
		if ctx.ShowSearchBar && a.activeOvl != overlaySearch {
			if q := strings.TrimSpace(a.searchInput.Value()); q != "" {
				filterChip = ansiStyled("  "+fmt.Sprintf(T("search_filter_active"), q), yellow, "", true) +
					" " + a.renderChip(actionClearFilter)
			}
		}

		// Right annotation (e.g. "← Playlists" for the playlist track level).
		rightAnnotation := ctx.HeaderRight()

		// When collapsed, replace annotation with compact play status.
		var playStatus string
		if !a.showMiniPlayer() && a.currentTrack != nil {
			titleW := strWidth(title)
			countW := strWidth(countText)
			filterW := strWidth(filterChip)
			rightAnnotationW := strWidth(rightAnnotation)
			remainW := innerW - titleW - countW - filterW - rightAnnotationW - 2
			playStatus = a.buildCollapsedPlayStatus(remainW)
		}

		if playStatus != "" {
			usedW := strWidth(title) + strWidth(countText) + strWidth(filterChip) + strWidth(rightAnnotation)
			gap := innerW - usedW - strWidth(playStatus)
			if gap < 1 {
				gap = 1
			}
			sb.WriteString(clipToWidth(title+count+filterChip+rightAnnotation+
				strings.Repeat(" ", gap)+playStatus, innerW) + "\n")
		} else {
			sb.WriteString(clipToWidth(title+count+filterChip+rightAnnotation, innerW) + "\n")
		}
	}
	sb.WriteString(ansiStyled(strings.Repeat("─", innerW), surface1, "", false) + "\n")

	headerLines := 2
	if searchActive {
		headerLines = 3
	}
	maxRows := innerH - headerLines
	if maxRows < 0 {
		maxRows = 0
	}

	// ── Row rendering ────────────────────────────────────────────────────────
	total := ctx.Count()
	cursor := *ctx.CursorPos

	if total == 0 {
		emptyKey := ctx.EmptyMsg
		if emptyKey == "" {
			emptyKey = "no_tracks_hint"
		}
		emptyText := T(emptyKey)
		searchEmpty := false
		if q := strings.TrimSpace(a.searchInput.Value()); q != "" && ctx.ShowSearchBar {
			searchEmpty = true
			emptyText = fmt.Sprintf(T("no_search_results"), q) + "\n" + T("search_clear_hint") +
				" " + a.renderChip(actionClearFilter)
		}
		if !searchEmpty && len(ctx.EmptyHints) > 0 {
			var chips []string
			for _, action := range ctx.EmptyHints {
				if bd, ok := registry.bindingFor(action); ok {
					chips = append(chips, "❮"+bd.ShortKey+"❯ "+T(bd.LabelKey))
				}
			}
			if len(chips) > 0 {
				emptyText += "\n" + strings.Join(chips, "  ")
			}
		}
		sb.WriteString(centerEmptyLines(strings.Split(emptyText, "\n"), innerW, maxRows))
		content := strings.TrimRight(sb.String(), "\n")
		return renderPanelBorder(content, innerW, innerH)
	}

	start, end := visibleWindow(cursor, total, maxRows)

	// Column widths are identical for every row; compute them once.
	const leftFixW = 2
	rightColW := a.trackRightColW(innerW, leftFixW)
	midAvail := innerW - leftFixW - rightColW
	if midAvail < 4 {
		midAvail = 4
		// The panel is too narrow for the minimum middle column plus the
		// right column: shrink the right column so the row never wraps.
		if rest := innerW - leftFixW - midAvail; rest < rightColW {
			rightColW = rest
		}
		if rightColW < 0 {
			rightColW = 0
		}
	}

	for i := start; i < end; i++ {
		t := ctx.TrackAt(i)
		isSelected := i == cursor
		isPlaying := a.currentTrack != nil && a.currentTrack.ID == t.ID

		// ── Left: playing icon (fixed 2 cols) ─────────────────────────────
		icon := "  "
		if isPlaying {
			icon = iconPlaying() + " "
		}

		// ── Right: format + duration (sized to widest track, min 10) ──────
		rightText := trackRightColText(&t)
		rightPadded := fitWidthLeft(rightText, rightColW)

		midText := rowMidText(t)
		var midPadded string

		if ctx.UseMarquee {
			// Local tab: use marquee for the selected row.
			switch {
			case isPlaying && isSelected:
				core := strings.TrimRight(a.mqRow.Render(midAvail), " ")
				coreW := strWidth(core)
				midPadded = gradientTextBg(core, true, surface0, gradientColors...) +
					padRight("", midAvail-coreW)
			case isSelected:
				midPadded = a.mqRow.Render(midAvail)
			case isPlaying:
				cut := truncate(midText, midAvail)
				midPadded = gradientText(cut, true, gradientColors...) +
					padRight("", midAvail-strWidth(cut))
			default:
				midPadded = fitWidth(midText, midAvail)
			}
		} else {
			// Playlist / Online tab: static truncation.
			cut := truncate(midText, midAvail)
			switch {
			case isPlaying && isSelected:
				midPadded = gradientTextBg(cut, true, surface0, gradientColors...) +
					padRight("", midAvail-strWidth(cut))
			case isPlaying:
				midPadded = gradientText(cut, true, gradientColors...) +
					padRight("", midAvail-strWidth(cut))
			default:
				midPadded = fitWidth(cut, midAvail)
			}
		}

		// ── Assemble line ─────────────────────────────────────────────────
		var line string
		switch {
		case isPlaying && isSelected:
			line = fgColorBoldBg(icon, blue, surface0) +
				midPadded +
				fgColorBoldBg(rightPadded, blue, surface0)
		case isPlaying:
			line = fgColorBold(icon, blue) + midPadded + fgColorBold(rightPadded, blue)
		default:
			line = icon + midPadded + rightPadded
		}

		// Apply the row style directly (the four row states are just
		// foreground/background/bold combinations); output is byte-identical
		// to styleTrackRow*.Render(line).
		switch {
		case isPlaying && isSelected:
			sb.WriteString(ansiStyled(line, "", surface0, true) + "\n")
		case isPlaying:
			sb.WriteString(ansiStyled(line, "", "", true) + "\n")
		case isSelected:
			sb.WriteString(ansiStyled(line, text, surface0, true) + "\n")
		default:
			sb.WriteString(ansiStyled(line, subtext0, "", false) + "\n")
		}
	}

	content := strings.TrimRight(sb.String(), "\n")
	return renderPanelBorder(content, innerW, innerH)
}
