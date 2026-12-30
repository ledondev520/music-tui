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

	title := ansiStyled(iconWithSpace(icon)+T("library_title")+" · "+viewLabel, lavender, "", true)
	countTmpl := T("library_count")
	var count string
	if prefix, suffix, ok := splitCountTemplate(countTmpl); ok {
		var cb strings.Builder
		cb.Grow(len(prefix) + 12 + len(suffix) + 8)
		cb.WriteString("  ")
		cb.WriteString(prefix)
		writeIntBytes(&cb, len(groups))
		cb.WriteString(suffix)
		count = ansiStyled(cb.String(), overlay0, "", false)
	} else {
		count = ansiStyled(fmt.Sprintf("  "+countTmpl, len(groups)), overlay0, "", false)
	}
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
	sb.WriteString(panelDividerRow(innerW) + "\n")

	const headerLines = 2
	maxRows := innerH - headerLines
	if maxRows < 0 {
		maxRows = 0
	}

	if len(groups) == 0 {
		empty := ansiStyled(T("no_tracks_hint"), overlay0, "", false)
		sb.WriteString(centerBlock(empty, innerW, maxRows))
		return renderPanelBorder(strings.TrimRight(sb.String(), "\n"), innerW, innerH)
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

	ic := iconAlbum()
	if a.view == libraryViewArtists {
		ic = iconArtist()
	}
	iconCol := strings.Repeat(" ", leftFixW)
	if ic != "" {
		iconCol = ic + " "
	}
	countPre, countSuf, countSimple := "", "", false
	if strings.Count(countTmpl, "%d") == 1 && strings.Count(countTmpl, "%") == 1 {
		idx := strings.Index(countTmpl, "%d")
		countPre = countTmpl[:idx]
		countSuf = countTmpl[idx+2:]
		countSimple = true
	}

	start, end := visibleWindow(a.groupCursor, len(groups), maxRows)
	visible := end - start
	if visible < 0 {
		visible = 0
	}
	sb.Grow(innerW*(visible+2) + 256)
	for i := start; i < end; i++ {
		g := groups[i]
		isSelected := i == a.groupCursor

		title := a.groupTitle(g)
		var sub string
		if a.view == libraryViewAlbums {
			sub = a.groupSubtitle(g)
		}

		if countSimple {
			n := len(g.IDs)
			preW, sufW := strWidth(countPre), strWidth(countSuf)
			dw := digitsWidth(n)
			rw := preW + dw + sufW
			fits := rw <= rightColW
			titleW := strWidth(title)
			subW := 0
			if sub != "" {
				subW = strWidth(sub) + 3
			}
			midW := titleW + subW
			if midW <= midAvail {
				// Plain fitting row: write straight into the panel builder.
				row := func(s *strings.Builder) {
					s.WriteString(iconCol)
					s.WriteString(title)
					if sub != "" {
						s.WriteString(" · ")
						s.WriteString(sub)
					}
					if pad := midAvail - midW; pad > 0 {
						writeSpaces(s, pad)
					}
					if fits {
						if pad := rightColW - rw; pad > 0 {
							writeSpaces(s, pad)
						}
						s.WriteString(countPre)
						writeIntBytes(s, n)
						s.WriteString(countSuf)
					} else {
						writeFitWidthLeftRow(s, countPre, n, countSuf, rightColW)
					}
				}
				switch lipgloss.ColorProfile().Name() {
				case "TrueColor":
					if isSelected {
						writeStyledOpen(&sb, text, surface0, true)
						row(&sb)
						sb.WriteString("\x1b[0m\n")
					} else {
						writeStyledOpen(&sb, subtext0, "", false)
						row(&sb)
						sb.WriteString("\x1b[0m\n")
					}
				case "Ascii":
					row(&sb)
					sb.WriteByte('\n')
				default:
					var lb strings.Builder
					row(&lb)
					if isSelected {
						sb.WriteString(ansiStyled(lb.String(), text, surface0, true) + "\n")
					} else {
						sb.WriteString(ansiStyled(lb.String(), subtext0, "", false) + "\n")
					}
				}
				continue
			}
		}

		mid := title
		if sub != "" {
			mid += " · " + sub
		}
		mid = fitWidth(mid, midAvail)

		countStr := fitWidthLeft(fmt.Sprintf(countTmpl, len(g.IDs)), rightColW)

		line := iconCol + mid + countStr
		if isSelected {
			sb.WriteString(ansiStyled(line, text, surface0, true) + "\n")
		} else {
			sb.WriteString(ansiStyled(line, subtext0, "", false) + "\n")
		}
	}

	return renderPanelBorder(strings.TrimRight(sb.String(), "\n"), innerW, innerH)
}

// splitCountTemplate splits a single-%d count template into its prefix,
// rendered number and suffix; ok is false when the template is not a simple
// single-%d format.
func splitCountTemplate(tmpl string) (pre, suf string, ok bool) {
	if strings.Count(tmpl, "%d") != 1 || strings.Count(tmpl, "%d") != strings.Count(tmpl, "%") {
		return "", "", false
	}
	idx := strings.Index(tmpl, "%d")
	return tmpl[:idx], tmpl[idx+2:], true
}
