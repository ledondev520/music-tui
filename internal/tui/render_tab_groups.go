package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// renderGroupList renders the Albums or Artists view for the Library tab.
func (a *App) renderGroupList(innerW, innerH int) string {
	groups := a.activeGroups()
	viewLabel := T("library_view_albums")
	icon := iconAlbum()
	if a.view == libraryViewArtists {
		viewLabel = T("library_view_artists")
		icon = iconArtist()
	}

	title := stylePanelTitle.Render(iconWithSpace(icon) + T("library_title") + " · " + viewLabel)
	count := styleTrackMeta.Render(fmt.Sprintf("  "+T("library_count"), len(groups)))
	header := title + count
	if !a.showMiniPlayer() && a.currentTrack != nil {
		remainW := innerW - strWidth(header) - 2
		if ps := a.buildCollapsedPlayStatus(remainW); ps != "" {
			gap := innerW - strWidth(header) - strWidth(ps)
			if gap < 1 {
				gap = 1
			}
			header = header + strings.Repeat(" ", gap) + ps
		}
	}

	var sb strings.Builder
	sb.WriteString(clipToWidth(header, innerW) + "\n")
	sb.WriteString(styleDivider.Render(strings.Repeat("─", innerW)) + "\n")

	const headerLines = 2
	maxRows := innerH - headerLines
	if maxRows < 0 {
		maxRows = 0
	}

	if len(groups) == 0 {
		empty := styleOverlayMuted.Render(T("no_tracks_hint"))
		sb.WriteString(lipgloss.Place(innerW, maxRows, lipgloss.Center, lipgloss.Center, empty))
		return stylePanelBorder.Width(innerW).Height(innerH).Render(strings.TrimRight(sb.String(), "\n"))
	}

	// Left icon column width follows the actual display width of the active
	// icon set's album/artist glyph (+ one separating space); an empty glyph
	// keeps the 2-column blank placeholder.
	leftIconW := 0
	if ic := iconAlbum(); ic != "" {
		leftIconW = strWidth(ic) + 1
	}
	if a.view == libraryViewArtists {
		if ic := iconArtist(); ic != "" {
			leftIconW = strWidth(ic) + 1
		}
	}
	leftFixW := leftIconW
	if leftFixW < 2 {
		leftFixW = 2
	}
	// Right count column: wide enough for the widest localized count text in
	// this view (at least 10 cols), shrunk when the panel is narrow so the
	// middle title column keeps at least 4 cols.
	rightColW := 10
	maxN := a.albumGroupMaxN
	groupsView := a.view == libraryViewAlbums
	if !groupsView {
		maxN = a.artistGroupMaxN
	}
	if w, ok := countTextWidth(T("library_count"), maxN); ok {
		if w > rightColW {
			rightColW = w
		}
	} else {
		for _, g := range groups {
			if w := strWidth(fmt.Sprintf(T("library_count"), len(g.IDs))); w > rightColW {
				rightColW = w
			}
		}
	}
	if maxW := innerW - leftFixW - 4; rightColW > maxW {
		rightColW = maxW
	}
	if rightColW < 0 {
		rightColW = 0
	}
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

	start, end := visibleWindow(a.groupCursor, len(groups), maxRows)
	for i := start; i < end; i++ {
		g := groups[i]
		isSelected := i == a.groupCursor

		ic := iconAlbum()
		if a.view == libraryViewArtists {
			ic = iconArtist()
		}
		iconCol := strings.Repeat(" ", leftFixW)
		if ic != "" {
			iconCol = ic + " "
		}

		mid := a.groupTitle(g)
		if sub := a.groupSubtitle(g); sub != "" && a.view == libraryViewAlbums {
			mid += " · " + sub
		}
		mid = padRight(truncate(mid, midAvail), midAvail)

		countStr := padLeft(truncate(fmt.Sprintf(T("library_count"), len(g.IDs)), rightColW), rightColW)

		line := iconCol + mid + countStr
		style := styleTrackRowDefault
		if isSelected {
			style = styleTrackRowSelected
		}
		sb.WriteString(style.Render(line) + "\n")
	}

	return stylePanelBorder.Width(innerW).Height(innerH).Render(strings.TrimRight(sb.String(), "\n"))
}
