package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// Pre-declared settings-row styles.  The selected variants paint the row with
// surface0; the unselected ones reuse the shared overlay styles.
var (
	styleSettingsSpace         = lipgloss.NewStyle()
	styleSettingsSpaceSelected = lipgloss.NewStyle().Background(lipgloss.Color(surface0))
	styleSettingsLabel         = styleOverlayKey
	styleSettingsLabelSelected = styleOverlayKey.
					Background(lipgloss.Color(surface0)).
					Foreground(lipgloss.Color(mauve))
	styleSettingsValue         = styleOverlayValue
	styleSettingsValueSelected = styleOverlayValue.Background(lipgloss.Color(surface0))
)

// overlayInnerW returns the usable content width (columns) for an overlay box
// given the current terminal width.  It subtracts the box border (2 cols each
// side = 2 total for RoundedBorder) and the horizontal padding defined by
// styleOverlayBox.Padding(1, 2) (2 cols each side = 4 total), plus a small
// outer margin so the box never touches the terminal edges.
//
//	available = a.W - border(2) - padding(4) - outerMargin(4)
//
// The result is clamped to [minW, idealW].
func (a *App) overlayInnerW(idealW, minW int) int {
	const boxBorderW = 2   // left + right border chars
	const boxPadW = 4      // Padding(1,2) → 2 left + 2 right
	const outerMarginW = 4 // keep 2 cols free on each side of the box
	avail := a.W - boxBorderW - boxPadW - outerMarginW
	// The terminal width is a hard limit: never expand past the space that
	// is actually available just to reach minW.
	if avail < 1 {
		avail = 1
	}
	if avail > idealW {
		avail = idealW
	}
	return avail
}

// All three overlays (help, info, settings) share the same ideal and minimum
// content widths so they appear the same size on wide terminals.
//
// idealOverlayW is derived from the widest help action string across both
// languages (Chinese "设置（音乐目录…）" = 58 cols) plus the key-chip column:
//
//	2(indent) + 14(keyColW) + 2(gap) + 58(maxAction) = 76
const (
	idealOverlayW = 72
	minOverlayW   = 28
)

// renderFooterChips builds an overlay footer from the registry. The last chip
// is always the cancel/close action.
func (a *App) renderFooterChips(s Scope) string {
	var sb strings.Builder
	sb.WriteString("  ")
	for _, h := range a.footerHints(s) {
		sb.WriteString(ansiStyled("❮"+h.key+"❯", lavender, "", true))
		sb.WriteString(ansiStyled(" "+h.label+"  ", overlay0, "", false))
	}
	return sb.String()
}

// renderChip renders one registry chip for inline hints.
func (a *App) renderChip(action ActionID) string {
	bd, ok := registry.bindingFor(action)
	if !ok {
		return ""
	}
	return ansiStyled("❮"+bd.ShortKey+"❯", lavender, "", true)
}

// ── Help overlay ──────────────────────────────────────────────────────────────

func (a *App) renderHelpOverlay() string {
	const keyColW = 14
	innerW := a.overlayInnerW(idealOverlayW, minOverlayW)
	actionW := innerW - 2 - keyColW - 2
	if actionW < 8 {
		actionW = 8
	}

	div := ansiStyled(strings.Repeat("─", innerW), overlay0, "", false)
	titleRows := []string{
		ansiStyled(iconWithSpace(iconHelp())+T("help_title"), mauve, "", true),
		div,
	}

	renderBinding := func(h keyHint) string {
		chip := ansiStyled("❮"+h.key+"❯", lavender, "", true)
		chipW := 2 + strWidth(h.key)
		if chipW < keyColW {
			chip += strings.Repeat(" ", keyColW-chipW)
		}
		action := h.label
		if strWidth(action) > actionW {
			action = truncate(action, actionW)
		}
		return "  " + chip + "  " + ansiStyled(action, text, "", false)
	}

	var bodyRows []string
	for _, sec := range a.helpSectionsRendered(a.currentContextScope()) {
		bodyRows = append(bodyRows, ansiStyled("  "+sec.title, overlay0, "", false))
		for _, row := range sec.rows {
			bodyRows = append(bodyRows, renderBinding(row))
		}
		bodyRows = append(bodyRows, "")
	}

	hintRows := []string{"", a.renderFooterChips(scopeOverlayHelp),
		ansiStyled("  "+T("help_close_key"), overlay0, "", false)}

	return a.renderScrollableOverlay(titleRows, bodyRows, hintRows, innerW)
}

// ── Info overlay ──────────────────────────────────────────────────────────────

func (a *App) renderInfoOverlay() string {
	t := a.infoTarget()

	// labelW: fixed width for the field-name column.
	// valueW: remaining width for the field value (adaptive).
	const labelW = 14
	innerW := a.overlayInnerW(idealOverlayW, minOverlayW)
	valueW := innerW - 2 - labelW - 2
	if valueW < 10 {
		valueW = 10
	}
	// indent aligns continuation lines with the value column.
	indent := strings.Repeat(" ", 2+labelW+2)

	div := ansiStyled(strings.Repeat("─", innerW), overlay0, "", false)
	titleRows := []string{
		ansiStyled(iconWithSpace(iconInfo())+T("info_title"), mauve, "", true),
		div,
	}

	row := func(label, value string) []string {
		if value == "" {
			return nil
		}
		labelText := ansiStyled(label, lavender, "", true)
		lw := strWidth(label)
		if lw < labelW {
			labelText += strings.Repeat(" ", labelW-lw)
		}
		segments := wrapText(value, valueW)
		var result []string
		for i, seg := range segments {
			v := ansiStyled(seg, text, "", false)
			if i == 0 {
				result = append(result, "  "+labelText+"  "+v)
			} else {
				result = append(result, indent+v)
			}
		}
		return result
	}

	var bodyRows []string
	bodyRows = append(bodyRows, "")
	if t != nil {
		for _, lines := range [][]string{
			row(T("label_title"), t.DisplayTitle()),
			row(T("label_artist"), displayArtist(*t)),
			row(T("label_album_artist"), library.SanitizeDisplayText(t.AlbumArtist)),
			row(T("label_album"), library.SanitizeDisplayText(t.Album)),
			row(T("label_year"), library.SanitizeDisplayText(t.Year)),
			row(T("label_track"), library.SanitizeDisplayText(t.TrackNumber)),
			row(T("label_genre"), library.SanitizeDisplayText(t.Genre)),
			row(T("label_comment"), library.SanitizeDisplayText(t.Comment)),
			row(T("label_duration"), formatDuration(t.Duration)),
			row(T("label_format"), t.Format()),
			row(T("label_path"), library.SanitizeDisplayText(t.Path)),
		} {
			bodyRows = append(bodyRows, lines...)
		}
	} else {
		bodyRows = append(bodyRows, ansiStyled("  "+T("info_no_track"), overlay0, "", false))
	}

	hintRows := []string{"", a.renderFooterChips(scopeOverlayInfo),
		ansiStyled("  "+T("help_close_key"), overlay0, "", false)}

	return a.renderScrollableOverlay(titleRows, bodyRows, hintRows, innerW)
}

// ── Settings overlay ──────────────────────────────────────────────────────────

func (a *App) renderSettingsOverlay() string {
	// lineW: total content width (adaptive), shared with the other overlays.
	// labelColW: fixed width for the label chip column (9 visible + 2 padding = 11).
	const labelColW = 11
	lineW := a.overlayInnerW(idealOverlayW, minOverlayW)
	inputW := lineW - labelColW - 4 // 2(indent) + 2(gap)
	if inputW < 8 {
		inputW = 8
	}

	title := ansiStyled("  "+T("settings_title"), mauve, "", true)
	topDiv := ansiStyled(strings.Repeat("─", lineW), overlay0, "", false)

	sectionLabel := func(label string) string {
		fill := lineW - strWidth(label) - 4
		if fill < 0 {
			fill = 0
		}
		return ansiStyled("── "+label+" "+strings.Repeat("─", fill), overlay0, "", false)
	}

	// Styles are pre-declared: lipgloss.Style is a value, so selecting one does
	// not allocate per field per frame.
	spaceStyle := func(active bool) lipgloss.Style {
		if active {
			return styleSettingsSpaceSelected
		}
		return styleSettingsSpace
	}

	labelStyle := func(active bool) lipgloss.Style {
		if active {
			return styleSettingsLabelSelected
		}
		return styleSettingsLabel
	}
	valueStyle := func(active bool) lipgloss.Style {
		if active {
			return styleSettingsValueSelected
		}
		return styleSettingsValue
	}

	buildFieldLine := func(label, value string, active bool) string {
		sp := spaceStyle(active)
		line := sp.Render("  ") + label + sp.Render("  ") + value
		if active {
			return styleSettingsSelected.Width(lineW).Render(line)
		}
		return line
	}

	// ── Music Library section ─────────────────────────────────────────────
	dirActive := a.settingsActive == settingsFieldMusicDir
	dirPad := labelColW - 2 - strWidth(T("settings_dir_label"))
	if dirPad < 0 {
		dirPad = 0
	}
	dirLabel := labelStyle(dirActive).Render(T("settings_dir_label") + strings.Repeat(" ", dirPad))
	var dirView string
	if dirActive && a.settingsEditing {
		a.musicDirInput.Width = inputW
		dirView = a.musicDirInput.View()
	} else {
		val := a.musicDirInput.Value()
		if strWidth(val) > inputW {
			val = ansi.TruncateLeft(val, strWidth(val)-inputW+1, "…")
		}
		dirView = valueStyle(dirActive).Render(val)
	}
	dirLine := buildFieldLine(dirLabel, dirView, dirActive)
	reloadHint := "  " + a.renderChip(actionReload) + ansiStyled(" "+T("settings_reload_hint"), overlay0, "", false)

	// ── 8-bit Conversion section ──────────────────────────────────────────
	optsActive := a.settingsActive == settingsFieldChipOpts
	optsPad := labelColW - 2 - strWidth(T("settings_opts_label"))
	if optsPad < 0 {
		optsPad = 0
	}
	optsLabel := labelStyle(optsActive).Render(T("settings_opts_label") + strings.Repeat(" ", optsPad))
	var optsView string
	if optsActive && a.settingsEditing {
		a.settingsInput.Width = inputW
		optsView = a.settingsInput.View()
	} else {
		val := a.settingsInput.Value()
		if strWidth(val) > inputW {
			val = truncate(val, inputW)
		}
		optsView = valueStyle(optsActive).Render(val)
	}
	optsLine := buildFieldLine(optsLabel, optsView, optsActive)
	optsHint := ansiStyled("  "+T("settings_opts_hint"), overlay0, "", false)
	optsEx := ansiStyled("  "+T("settings_opts_example"), overlay0, "", false)

	// ── Language section ──────────────────────────────────────────────────
	langActive := a.settingsActive == settingsFieldLanguage
	langPad := labelColW - 2 - strWidth(T("settings_lang_label"))
	if langPad < 0 {
		langPad = 0
	}
	langLabel := labelStyle(langActive).Render(T("settings_lang_label") + strings.Repeat(" ", langPad))
	var langView string
	if ActiveLang() == LangZH {
		langView = valueStyle(langActive).Render(T("settings_lang_zh"))
	} else {
		langView = valueStyle(langActive).Render(T("settings_lang_en"))
	}
	langLine := buildFieldLine(langLabel, langView, langActive)

	// ── Format filter section ─────────────────────────────────────────────
	fmtActive := a.settingsActive == settingsFieldFormat
	fmtPad := labelColW - 2 - strWidth(T("settings_fmt_label"))
	if fmtPad < 0 {
		fmtPad = 0
	}
	fmtLabel := labelStyle(fmtActive).Render(T("settings_fmt_label") + strings.Repeat(" ", fmtPad))
	fmtLine := buildFieldLine(fmtLabel, valueStyle(fmtActive).Render(formatPrefLabel(a.formatPref)), fmtActive)

	// ── Icon set section ───────────────────────────────────────────────────
	iconSetActive := a.settingsActive == settingsFieldIconSet
	iconSetPad := labelColW - 2 - strWidth(T("settings_icon_set_label"))
	if iconSetPad < 0 {
		iconSetPad = 0
	}
	iconSetLabel := labelStyle(iconSetActive).Render(T("settings_icon_set_label") + strings.Repeat(" ", iconSetPad))
	iconSetLine := buildFieldLine(iconSetLabel, valueStyle(iconSetActive).Render(iconSetDisplayLabel(ActiveIconSet())), iconSetActive)

	// ── Footer ────────────────────────────────────────────────────────────
	footerScope := scopeOverlaySettingsBrowse
	if a.settingsEditing {
		footerScope = scopeOverlaySettingsEdit
	}
	footer := a.renderFooterChips(footerScope)

	titleRows := []string{title, topDiv}

	rowText := func(row settingsRow) string {
		switch row {
		case settingsRowSectionLib:
			return sectionLabel(T("settings_section_lib"))
		case settingsRowDir:
			return dirLine
		case settingsRowReload:
			return reloadHint
		case settingsRowSectionChip:
			return sectionLabel(T("settings_section_chip"))
		case settingsRowOpts:
			return optsLine
		case settingsRowOptsHint:
			return optsHint
		case settingsRowOptsEx:
			return optsEx
		case settingsRowSectionLang:
			return sectionLabel(T("settings_section_lang"))
		case settingsRowLang:
			return langLine
		case settingsRowSectionFmt:
			return sectionLabel(T("settings_section_fmt"))
		case settingsRowFmt:
			return fmtLine
		case settingsRowSectionIcon:
			return sectionLabel(T("settings_section_icon"))
		case settingsRowIcon:
			return iconSetLine
		default:
			return ""
		}
	}
	bodyRows := make([]string, 0, len(settingsBodyPlan))
	for _, row := range settingsBodyPlan {
		bodyRows = append(bodyRows, rowText(row))
	}

	hintRows := []string{topDiv, footer}

	return a.renderScrollableOverlay(titleRows, bodyRows, hintRows, lineW)
}

// renderScrollableOverlay renders a scrollable modal overlay centred on screen.
//
// innerW is the content width (columns) computed by overlayInnerW.  Every row
// is clipped to innerW before being passed to lipgloss so the box never grows
// wider than intended regardless of what the callers put in the rows slices.
// scrollOverlayToCursor adjusts ovlScrollRow so that cursor stays inside the
// visible body of a scrollable overlay.
// overlayBodyAvail returns the approximate number of visible body rows in a
// scrollable overlay: terminal height minus overlay chrome (boxBorderH=2 +
// boxPadV=2 + outerMargin=2 + titleRows=2 + hintRows=2 = 10 fixed rows).
func (a *App) overlayBodyAvail() int {
	return a.overlayBodyAvailFor(2)
}

// overlayBodyAvailFor returns the visible body rows of a scrollable overlay
// whose hint section occupies hintRows rows (title is always 2 rows: title +
// divider; box border, vertical padding and outer margin are 2 rows each).
func (a *App) overlayBodyAvailFor(hintRows int) int {
	const fixedRows = 2 + 2 + 2 + 2 // border + pad + margin + title
	bodyAvail := a.H - fixedRows - hintRows
	if bodyAvail < 1 {
		bodyAvail = 1
	}
	return bodyAvail
}

func (a *App) scrollOverlayToCursor(cursor int) {
	bodyAvail := a.overlayBodyAvail()
	if cursor < a.ovlScrollRow {
		a.ovlScrollRow = cursor
	} else if cursor >= a.ovlScrollRow+bodyAvail {
		a.ovlScrollRow = cursor - bodyAvail + 1
	}
}

func (a *App) renderScrollableOverlay(titleRows, bodyRows, hintRows []string, innerW int) string {
	return a.renderScrollableOverlayLazy(titleRows, len(bodyRows), func(i int) string {
		return bodyRows[i]
	}, hintRows, innerW)
}

// renderScrollableOverlayLazy renders a scrollable modal overlay whose body
// rows are produced on demand: rowAt is only called for indices inside the
// visible window, so large lists (e.g. a long play queue) do not pay the cost
// of styling every row on each frame.  total is the number of logical body
// rows; when total is 0, rowAt is called with 0 to render the empty-state line.
// clipOverlayRow clips a pre-rendered overlay row to innerW visible columns.
// A single-line row that already fits is returned unchanged without going
// through lipgloss; everything else uses the MaxWidth style so the output is
// identical (ANSI-aware truncation, wrapping/control-character handling).
func clipOverlayRow(s string, innerW int, style lipgloss.Style) string {
	if !strings.ContainsAny(s, "\n\t\r") && strWidth(s) <= innerW {
		return s
	}
	return style.Render(s)
}

func (a *App) renderScrollableOverlayLazy(titleRows []string, total int, rowAt func(int) string, hintRows []string, innerW int) string {
	const boxBorderH = 2  // top + bottom rounded-border lines
	const boxPadV = 2     // styleOverlayBox.Padding(1, 2) → 1 top + 1 bottom
	const outerMargin = 2 // keep 1 blank line above and below the box

	// clipRow clips a pre-rendered (possibly ANSI-coloured) string to innerW
	// visible columns.  This prevents any single row from stretching the box
	// beyond the intended width.
	clipStyle := lipgloss.NewStyle().MaxWidth(innerW)
	clipRow := func(s string) string { return clipOverlayRow(s, innerW, clipStyle) }

	clip := func(rows []string) []string {
		out := make([]string, len(rows))
		for i, r := range rows {
			out[i] = clipRow(r)
		}
		return out
	}
	titleRows = clip(titleRows)
	hintRows = clip(hintRows)

	if total == 0 {
		total = 1
	}

	// Maximum usable rows inside the box (excluding the box's own border+padding).
	maxInner := a.H - boxBorderH - boxPadV - outerMargin
	if maxInner < len(titleRows)+len(hintRows)+1 {
		maxInner = len(titleRows) + len(hintRows) + 1
	}

	// Rows available for the body after reserving title + divider row + hint.
	bodyAvail := maxInner - len(titleRows) - len(hintRows)
	if bodyAvail < 1 {
		bodyAvail = 1
	}

	// Clamp scroll offset.
	maxOffset := total - bodyAvail
	if maxOffset < 0 {
		maxOffset = 0
	}
	offset := a.ovlScrollRow
	if offset < 0 {
		offset = 0
	}
	if offset > maxOffset {
		offset = maxOffset
	}
	a.ovlScrollRow = offset // write back clamped value

	// Visible body slice: only these rows are rendered.
	end := offset + bodyAvail
	if end > total {
		end = total
	}
	visibleBody := make([]string, 0, end-offset)
	for i := offset; i < end; i++ {
		visibleBody = append(visibleBody, clipRow(rowAt(i)))
	}

	// Build scroll indicator glyphs to embed in the hint row (no extra line).
	var scrollIndicator string
	if total > bodyAvail {
		up, down := " ", " "
		if offset > 0 {
			up = "↑"
		}
		if offset < maxOffset {
			down = "↓"
		}
		scrollIndicator = ansiStyled(" "+up+down, overlay0, "", false)
	}

	// Embed scroll indicator at the right end of the last hint row so it
	// doesn't consume an extra line.
	hintRowsRendered := make([]string, len(hintRows))
	copy(hintRowsRendered, hintRows)
	if scrollIndicator != "" && len(hintRowsRendered) > 0 {
		last := hintRowsRendered[len(hintRowsRendered)-1]
		hintRowsRendered[len(hintRowsRendered)-1] = last + scrollIndicator
	}

	// Assemble: title + visible body + hint (with embedded scroll indicator).
	var all []string
	all = append(all, titleRows...)
	all = append(all, visibleBody...)
	all = append(all, hintRowsRendered...)

	box := renderOverlayBox(all, innerW)

	// Centre the box vertically when it fits; pin to top (with margin) when
	// the terminal is too short.
	return strings.Repeat("\n", topPad) +
		centerBlock(box, a.W, a.H-topPad)
}

// ── Queue overlay ─────────────────────────────────────────────────────────────

func (a *App) renderQueueOverlay() string {
	innerW := a.overlayInnerW(idealOverlayW, minOverlayW)
	div := ansiStyled(strings.Repeat("─", innerW), overlay0, "", false)

	titleRows := []string{
		ansiStyled(iconWithSpace(iconQueue())+T("queue_title"), mauve, "", true),
		div,
	}

	total := len(a.ids)
	rowAt := func(i int) string {
		if total == 0 {
			return centerEmptyLines([]string{T("queue_empty")}, innerW, 1)
		}
		id := a.ids[i]
		text := T("queue_missing_track")
		if pos := a.trackPos(id); pos >= 0 && pos < len(a.tracks) {
			t := a.tracks[pos]
			text = t.DisplayTitle() + " · " + displayArtist(t)
		}
		row := fmt.Sprintf("%2d  %s", i+1, text)
		if i == a.cursor {
			return ansiStyled(padRight(row, innerW), text, surface0, true)
		}
		return ansiStyled(padRight(row, innerW), subtext0, "", false)
	}

	hintRows := []string{div, a.renderFooterChips(scopeOverlayQueue)}

	return a.renderScrollableOverlayLazy(titleRows, total, rowAt, hintRows, innerW)
}

// ── Delete-playlist confirm overlay ──────────────────────────────────────────

// renderDeletePlaylistOverlay renders a compact Yes/No confirm overlay for
// the "delete playlist" action.  It is intentionally minimal — just a title,
// the playlist name, and two key chips.
func (a *App) renderDeletePlaylistOverlay() string {
	const idealW = 44
	const minW = 28
	innerW := a.overlayInnerW(idealW, minW)
	div := ansiStyled(strings.Repeat("─", innerW), overlay0, "", false)

	pl := a.currentPlaylist()
	if a.deletePlaylistID != "" {
		if locked, ok := a.playlistByID(a.deletePlaylistID); ok {
			pl = locked
		} else {
			pl = store.Playlist{ID: a.deletePlaylistID}
		}
	}
	plName := a.playlistDisplayName(pl)

	titleRows := []string{
		ansiStyled(iconWithSpace(iconPlaylist())+T("playlist_delete_title"), mauve, "", true),
		div,
	}

	bodyRows := []string{
		"",
		"  " + ansiStyled(truncate(plName, innerW-2), text, "", false),
		"",
		"  " + ansiStyled(T("playlist_delete_confirm"), overlay0, "", false),
		"",
	}

	hintRows := []string{div, a.renderFooterChips(scopeConfirm)}

	return a.renderScrollableOverlay(titleRows, bodyRows, hintRows, innerW)
}

// ── Add-to-playlist overlay ───────────────────────────────────────────────────

// renderAddToPlaylistOverlay renders the playlist-picker overlay shown when
// the user presses 'a' in the Library tab.
func (a *App) renderAddToPlaylistOverlay() string {
	innerW := a.overlayInnerW(idealOverlayW, minOverlayW)
	div := ansiStyled(strings.Repeat("─", innerW), overlay0, "", false)

	if a.overlayCreating {
		titleRows := []string{
			ansiStyled(iconWithSpace(iconPlaylist())+T("playlist_create_add_title"), mauve, "", true),
			div,
		}
		bodyRows := []string{
			"",
			"  " + ansiStyled(T("playlist_new_prompt")+": ", yellow, "", true) + a.nameInput.View(),
			"",
		}
		hintRows := []string{div, a.renderFooterChips(scopeOverlayAddCreate)}
		return a.renderScrollableOverlay(titleRows, bodyRows, hintRows, innerW)
	}

	titleRows := []string{
		ansiStyled(iconWithSpace(iconPlaylist())+T("playlist_add_title"), mauve, "", true),
		div,
	}

	total := len(a.ovlPlaylists)
	rowAt := func(i int) string {
		if total == 0 {
			return "  " + ansiStyled(T("playlist_empty"), overlay0, "", false)
		}
		pl := a.ovlPlaylists[i]
		name := a.playlistDisplayName(pl)
		if i == a.ovlPlCursor {
			return ansiStyled(padRight("  "+iconCursor()+" "+name, innerW), text, surface0, true)
		}
		return ansiStyled(padRight("    "+name, innerW), subtext0, "", false)
	}

	hintRows := []string{div, a.renderFooterChips(scopeOverlayAddList)}

	return a.renderScrollableOverlayLazy(titleRows, total, rowAt, hintRows, innerW)
}
