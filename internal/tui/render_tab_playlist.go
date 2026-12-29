package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/lonsty/music-tui/internal/store"
)

// renderPlaylistTab renders the full body for the Playlist tab.
// It dispatches to the list view or the track view depending on depth.
func (a *App) renderPlaylistTab() string {
	left := a.renderPlaylistList()
	if !a.showMiniPlayer() {
		return left
	}
	var right string
	if a.rightMode == rightPanelLyrics {
		right = a.renderMiniLyrics()
	} else {
		right = a.renderMiniPlayer()
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, left, right)
}

// renderPlaylistList renders the left panel of the Playlist tab.
// When depth == list it shows all playlists; when depth == tracks it shows
// the tracks inside the selected playlist (with an optional inline add-panel).
func (a *App) renderPlaylistList() string {
	innerW := a.trackListInnerW()
	innerH := a.panelInnerH()

	if a.depth == playlistDepthTracks {
		return a.renderPlaylistTracks(innerW, innerH)
	}
	return a.renderPlaylistListLevel(innerW, innerH)
}

// ── Playlist list level ───────────────────────────────────────────────────────

func (a *App) renderPlaylistListLevel(innerW, innerH int) string {
	var sb strings.Builder

	// Header — show only the section title; no track/count number here.
	title := stylePanelTitle.Render(iconWithSpace(iconPlaylist()) + T("playlist_header"))
	header := title
	if !a.showMiniPlayer() && a.currentTrack != nil {
		remainW := innerW - strWidth(title) - 2
		if ps := a.buildCollapsedPlayStatus(remainW); ps != "" {
			gap := innerW - strWidth(title) - strWidth(ps)
			if gap < 1 {
				gap = 1
			}
			header = title + strings.Repeat(" ", gap) + ps
		}
	}
	sb.WriteString(clipToWidth(header, innerW) + "\n")
	sb.WriteString(styleDivider.Render(strings.Repeat("─", innerW)) + "\n")

	const headerLines = 2

	// Inline input (new / rename).
	inputLines := 0
	if a.inputMode != playlistInputNone {
		prompt := T("playlist_new_prompt")
		if a.inputMode == playlistInputRename {
			prompt = T("playlist_rename_prompt")
		}
		promptText := styleSearchPrompt.Render(prompt + ": ")
		a.syncNameInputWidth(innerW)
		sb.WriteString(clipToWidth(promptText+a.nameInput.View(), innerW) + "\n")
		sb.WriteString(clipToWidth(a.renderFooterChips(scopeInputName), innerW) + "\n")
		inputLines = 2
	}

	maxRows := innerH - headerLines - inputLines
	if maxRows < 0 {
		maxRows = 0
	}

	if len(a.playlists) == 0 {
		lines := []string{T("playlist_empty")}
		if bd, ok := registry.bindingFor(actionPlaylistNew); ok {
			lines = append(lines, "❮"+bd.ShortKey+"❯ "+T(bd.LabelKey))
		}
		sb.WriteString(centerEmptyLines(lines, innerW, maxRows))
	} else {
		// Use the cached right-column width (computed once when playlists
		// are loaded / modified) to avoid N DB queries per render frame.
		const leftFixW = 2
		midAvail, rightColW := playlistListCols(innerW, leftFixW, a.plListMaxColW)

		start, end := visibleWindow(a.listCursor, len(a.playlists), maxRows)
		for i := start; i < end; i++ {
			pl := a.playlists[i]
			isSelected := i == a.listCursor
			isFav := pl.ID == store.FavoritesPlaylistID

			// Left icon column (2 cols).
			leftIcon := "  "
			if isFav {
				leftIcon = fgColorBold(iconHeartFilled(), mauve) + " "
			}

			// Right: track count (loaded with the playlist list).  Truncate to
			// the column so narrow panels never wrap the count onto a second
			// line.
			countStr := fmt.Sprintf(T("playlist_track_count"), pl.TrackCount)
			rightStr := fgColor(padLeft(truncate(countStr, rightColW), rightColW), overlay0)

			// Middle: playlist name (elastic, marquee on selected row).
			var namePadded string
			if isSelected {
				// Use the marquee scroller for the selected row.
				namePadded = a.mqPlRow.Render(midAvail)
			} else {
				namePadded = padRight(truncate(a.playlistDisplayName(pl), midAvail), midAvail)
			}

			line := leftIcon + namePadded + rightStr

			var style lipgloss.Style
			if isSelected {
				style = styleTrackRowSelected
			} else {
				style = styleTrackRowDefault
			}
			sb.WriteString(style.Render(line) + "\n")
		}
	}

	content := strings.TrimRight(sb.String(), "\n")
	return stylePanelBorder.Width(innerW).Height(innerH).Render(content)
}

// ── Playlist track level ──────────────────────────────────────────────────────

func (a *App) renderPlaylistTracks(innerW, innerH int) string {
	if a.addingTracks {
		return a.renderPlaylistAddPanel(innerW, innerH)
	}
	return a.renderSharedTrackList(a.playlistTrackCtx(), innerW, innerH)
}

// renderPlaylistAddPanel renders the inline "add tracks" search panel that
// appears when a.addingTracks is true.  It is separate from the main track
// list so that the shared engine does not need to know about this mode.
func (a *App) renderPlaylistAddPanel(innerW, innerH int) string {
	var sb strings.Builder

	// Header: breadcrumb navigation — Playlists > playlist name + back hint.
	pl := a.currentPlaylist()
	title := stylePanelTitle.Render(
		iconWithSpace(iconPlaylist()) + T("playlist_header") +
			breadcrumbSep() + a.playlistDisplayName(pl))
	backHint := styleTrackMeta.Render("  " + T("playlist_back_hint"))
	sb.WriteString(clipToWidth(title+backHint, innerW) + "\n")
	sb.WriteString(styleDivider.Render(strings.Repeat("─", innerW)) + "\n")

	// Search input row, registry footer, then divider. The footer sits
	// directly below the input, matching the library search panel. Size the
	// input so long queries scroll horizontally with the cursor visible.
	prompt := styleSearchPrompt.Render(iconSearch() + " ")
	a.syncAddInputWidth(innerW)
	sb.WriteString(clipToWidth(prompt+a.addInput.View(), innerW) + "\n")
	sb.WriteString(clipToWidth(a.renderFooterChips(scopeInputAddTracks), innerW) + "\n")
	sb.WriteString(styleDivider.Render(strings.Repeat("─", innerW)) + "\n")

	const fixedRows = 5
	maxRows := innerH - fixedRows
	if maxRows < 0 {
		maxRows = 0
	}

	a.renderAddTrackResults(&sb, innerW, maxRows)

	content := strings.TrimRight(sb.String(), "\n")
	return stylePanelBorder.Width(innerW).Height(innerH).Render(content)
}

// renderAddTrackResults renders search results inside the add-tracks panel.
func (a *App) renderAddTrackResults(sb *strings.Builder, innerW, maxRows int) {
	results := a.addResults
	if len(results) == 0 {
		sb.WriteString(centerEmptyLines([]string{T("playlist_add_no_results")}, innerW, maxRows))
		return
	}

	// Build a set of track IDs already in this playlist for ✓ marking.
	// Merge delta changes from the current add-tracks session so that
	// recently toggled tracks show the correct icon immediately.
	inPlaylist := make(map[string]bool, len(a.plTracks))
	for _, t := range a.plTracks {
		inPlaylist[t.ID] = true
	}
	for id, v := range a.addDelta {
		if v > 0 {
			inPlaylist[id] = true
		} else if v < 0 {
			delete(inPlaylist, id)
		}
	}

	start, end := visibleWindow(a.addCursor, len(results), maxRows)
	for i := start; i < end; i++ {
		idx := results[i]
		if idx < 0 || idx >= len(a.tracks) {
			continue
		}
		t := a.tracks[idx]
		isSelected := i == a.addCursor

		const leftFixW = 2
		rightColW := a.trackRightColW(innerW, leftFixW)

		midAvail := innerW - leftFixW - rightColW
		if midAvail < 4 {
			midAvail = 4
			if rest := innerW - leftFixW - midAvail; rest < rightColW {
				rightColW = rest
			}
			if rightColW < 0 {
				rightColW = 0
			}
		}
		midText := rowMidText(t)
		midPadded := padRight(truncate(midText, midAvail), midAvail)
		rightText := trackRightColText(&t)
		rightPadded := padLeft(truncate(rightText, rightColW), rightColW)

		var line string
		if isSelected {
			// Use fgColorBold (no trailing reset) so the selection background
			// fills the entire row, including the checkmark icon column.
			var leftIcon string
			if inPlaylist[t.ID] {
				leftIcon = fgColorBoldBg(iconCheck(), mauve, surface0) + " "
			} else {
				leftIcon = "  "
			}
			line = leftIcon + midPadded + rightPadded
		} else {
			var leftIcon string
			if inPlaylist[t.ID] {
				leftIcon = fgColorBold(iconCheck(), mauve) + " "
			} else {
				leftIcon = "  "
			}
			line = leftIcon + midPadded + rightPadded
		}

		var style lipgloss.Style
		if isSelected {
			style = styleTrackRowSelected
		} else {
			style = styleTrackRowDefault
		}
		sb.WriteString(style.Render(line) + "\n")
	}
}

// currentPlaylist returns the playlist currently open in depth == tracks.
// Returns a zero Playlist if the cursor is out of range.
func (a *App) currentPlaylist() store.Playlist {
	if a.listCursor < 0 || a.listCursor >= len(a.playlists) {
		return store.Playlist{}
	}
	return a.playlists[a.listCursor]
}

// applyAddFilter rebuilds a.addResults from a.tracks using the addInput query.
// It uses the same matcher as the Local tab search.
func (a *App) applyAddFilter() {
	a.addResults = selectTrackIndices(a.tracks, a.addInput.Value(), a.formatPref)
	if a.addCursor >= len(a.addResults) {
		a.addCursor = len(a.addResults) - 1
	}
	if a.addCursor < 0 {
		a.addCursor = 0
	}
}

// playlistListCols returns the middle-column and right-count-column widths
// for the playlist list level.  maxColW is the cached widest count text width
// (at least 4).  When the panel is too narrow for the minimum middle column
// plus the right column, the right column shrinks (possibly to 0) so rows
// stay within innerW without wrapping.
func playlistListCols(innerW, leftFixW, maxColW int) (midAvail, rightColW int) {
	rightColW = maxColW
	if rightColW < 4 {
		rightColW = 4
	}
	midAvail = innerW - leftFixW - rightColW
	if midAvail < 4 {
		midAvail = 4
		if rest := innerW - leftFixW - midAvail; rest < rightColW {
			rightColW = rest
		}
		if rightColW < 0 {
			rightColW = 0
		}
	}
	return midAvail, rightColW
}
