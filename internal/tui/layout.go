package tui

import (
	"time"
)

// ── Layout helpers ────────────────────────────────────────────────────────────

const (
	topPad     = 0 // no top padding — altscreen starts at row 0
	tabBarH    = 1 // single line for tab labels (no separator row)
	statusBarH = 1
	borderH    = 2
	borderW    = 2

	// Layout proportions and thresholds.
	miniPlayerMinWidth   = 60   // terminal width below which the mini player is hidden
	trackListWidthRatio  = 0.55 // fraction of total width allocated to the track list
	trackListMinWidth    = 20   // minimum track list width in columns
	fullPlayerWidthRatio = 0.40 // fraction of total width allocated to the full-screen player panel
	fullPlayerMinWidth   = 24   // minimum full-screen player width in columns
	fullLyricsMinWidth   = 24   // minimum full-screen lyrics panel width in columns
	coverMinSize         = 4    // minimum cover art outerRows value

	// marqueeSep is the separator inserted between repetitions of scrolling text.
	marqueeSep = "  •  "

	// statusMsgDuration is how long a status-bar message stays visible before
	// it is automatically cleared.
	statusMsgDuration = 2 * time.Second
)

// bodyH is the available height for the main content panels.
func (a *App) bodyH() int {
	h := a.H - topPad - tabBarH - statusBarH
	if h < 4 {
		return 4
	}
	return h
}

// panelInnerH is the inner content height inside a bordered panel.
func (a *App) panelInnerH() int {
	h := a.bodyH() - borderH
	if h < 2 {
		return 2
	}
	return h
}

// trackPageSize is the number of rows moved by PageUp/PageDown: one viewport
// of track rows (panel height minus the header and divider).
func (a *App) trackPageSize() int {
	n := a.panelInnerH() - 2
	if n < 1 {
		return 1
	}
	return n
}

// searchPageSize is the number of result rows visible in the search panel:
// the inner panel height minus the search input row, the input footer and
// the divider (3 rows).
func (a *App) searchPageSize() int {
	n := a.panelInnerH() - 3
	if n < 1 {
		return 1
	}
	return n
}

// addTracksPageSize is the number of result rows visible in the playlist
// add-tracks panel: the inner panel height minus its fixed 5 header rows
// (title, divider, input, footer, divider).
func (a *App) addTracksPageSize() int {
	n := a.panelInnerH() - 5
	if n < 1 {
		return 1
	}
	return n
}

// showMiniPlayer returns true when the terminal is wide enough and the right
// panel is not collapsed.
func (a *App) showMiniPlayer() bool { return !a.rightCollapsed && a.W >= miniPlayerMinWidth }

// trackListOuterW returns the outer (border-inclusive) width of the track list.
func (a *App) trackListOuterW() int {
	if !a.showMiniPlayer() {
		return a.W
	}
	w := int(float64(a.W) * trackListWidthRatio)
	if w < trackListMinWidth {
		return trackListMinWidth
	}
	return w
}

// miniPlayerOuterW returns the outer width of the mini player panel.
func (a *App) miniPlayerOuterW() int { return a.W - a.trackListOuterW() }

// trackListInnerW / miniPlayerW are inner content widths.  They are clamped
// to at least one column so extremely narrow terminals never produce negative
// widths (which would panic in strings.Repeat or stretch the panel).
func (a *App) trackListInnerW() int {
	w := a.trackListOuterW() - borderW
	if w < 1 {
		return 1
	}
	return w
}

func (a *App) miniPlayerW() int {
	w := a.miniPlayerOuterW() - borderW
	if w < 1 {
		return 1
	}
	return w
}

// Fullscreen layout
func (a *App) fullBodyH() int {
	h := a.H - topPad - statusBarH - borderH
	if h < 4 {
		return 4
	}
	return h
}

// fullPlayerOuterW returns the fullscreen left-panel width.  On a terminal
// too narrow for the combined minimum widths the left panel takes the whole
// width and the lyrics panel is hidden, keeping all widths positive.
func (a *App) fullPlayerOuterW() int {
	w := int(float64(a.W) * fullPlayerWidthRatio)
	if w < fullPlayerMinWidth {
		w = fullPlayerMinWidth
	}
	if a.W < fullPlayerMinWidth+fullLyricsMinWidth {
		return maxInt(a.W, 1)
	}
	if w > a.W-fullLyricsMinWidth {
		w = a.W - fullLyricsMinWidth
	}
	return w
}

// fullLyricsVisible reports whether the fullscreen view has room for both the
// player panel and the lyrics panel side by side.
func (a *App) fullLyricsVisible() bool {
	return a.W >= fullPlayerMinWidth+fullLyricsMinWidth
}

func (a *App) fullLyricsOuterW() int {
	if !a.fullLyricsVisible() {
		return 0
	}
	return a.W - a.fullPlayerOuterW()
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
func (a *App) fullPlayerInnerW() int {
	w := a.fullPlayerOuterW() - borderW
	if w < 1 {
		return 1
	}
	return w
}
func (a *App) fullLyricsW() int { return a.fullLyricsOuterW() - borderW }

// syncSearchInputWidth sizes the inline search input to the panel inner width
// behind the search prompt so long queries scroll horizontally with the cursor
// visible instead of being clipped from the right.
func (a *App) syncSearchInputWidth(innerW int) {
	promptW := strWidth(ansiStyled(iconSearch()+" ", yellow, "", true)) + strWidth(a.searchInput.Prompt)
	a.searchInput.Width = maxInt(innerW-promptW-1, 1)
}

// syncAddInputWidth sizes the playlist add-tracks search input.
func (a *App) syncAddInputWidth(innerW int) {
	promptW := strWidth(ansiStyled(iconSearch()+" ", yellow, "", true)) + strWidth(a.addInput.Prompt)
	a.addInput.Width = maxInt(innerW-promptW-1, 1)
}

// syncNameInputWidth sizes the inline playlist name input.
func (a *App) syncNameInputWidth(innerW int) {
	var prompt string
	switch a.inputMode {
	case playlistInputRename:
		prompt = T("playlist_rename_prompt")
	case playlistInputImport:
		prompt = T("playlist_import_prompt")
	default:
		prompt = T("playlist_new_prompt")
	}
	promptW := strWidth(ansiStyled(prompt+": ", yellow, "", true)) + strWidth(a.nameInput.Prompt)
	a.nameInput.Width = maxInt(innerW-promptW-1, 1)
}
