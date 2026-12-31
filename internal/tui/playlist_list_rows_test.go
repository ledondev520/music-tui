package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/lonsty/music-tui/internal/store"
	"github.com/muesli/termenv"
)

// plainProfile reports whether the active colour profile is the colourless
// Ascii profile, in which direct-row writers emit plain text without SGR.
func plainProfile() bool { return lipgloss.ColorProfile().Name() == "Ascii" }

// legacyRenderPlaylistListLevel is the pre-optimisation reference rendering
// of the playlist list level used to verify byte-identical output.
func legacyRenderPlaylistListLevel(a *App, innerW, innerH int) string {
	var sb strings.Builder
	title := ansiStyled(iconWithSpace(iconPlaylist())+T("playlist_header"), lavender, "", true)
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
	sb.WriteString(panelDividerRow(innerW) + "\n")

	const headerLines = 2
	inputLines := 0
	if a.inputMode != playlistInputNone {
		prompt := T("playlist_new_prompt")
		if a.inputMode == playlistInputRename {
			prompt = T("playlist_rename_prompt")
		}
		promptText := ansiStyled(prompt+": ", yellow, "", true)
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
		const leftFixW = 2
		midAvail, rightColW := playlistListCols(innerW, leftFixW, a.plListMaxColW)
		start, end := visibleWindow(a.listCursor, len(a.playlists), maxRows)
		for i := start; i < end; i++ {
			pl := a.playlists[i]
			isSelected := i == a.listCursor
			isFav := pl.ID == store.FavoritesPlaylistID
			leftIcon := "  "
			if isFav {
				if plainProfile() {
					leftIcon = iconHeartFilled() + " "
				} else {
					leftIcon = fgColorBold(iconHeartFilled(), mauve) + " "
				}
			}
			countStr := fmt.Sprintf(T("playlist_track_count"), pl.TrackCount) + playlistListDurationSuffix(pl)
			rightStr := fitWidthLeft(countStr, rightColW)
			if !plainProfile() {
				rightStr = fgColor(rightStr, overlay0)
			}
			var namePadded string
			if isSelected {
				namePadded = a.mqPlRow.Render(midAvail)
			} else {
				namePadded = fitWidth(a.playlistDisplayName(pl), midAvail)
			}
			line := leftIcon + namePadded + rightStr
			if plainProfile() {
				sb.WriteString(line + "\n")
			} else if isSelected {
				sb.WriteString(ansiStyled(line, text, surface0, true) + "\n")
			} else {
				sb.WriteString(ansiStyled(line, subtext0, "", false) + "\n")
			}
		}
	}
	content := strings.TrimRight(sb.String(), "\n")
	return renderPanelBorder(content, innerW, innerH)
}

func TestPlaylistListRowsMatchLegacyAcrossProfiles(t *testing.T) {
	oldProf := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProf) })
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() {
		SetLang(oldLang)
		setIconSet(oldIcons)
	})
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)

	cases := []struct {
		name      string
		playlists []store.Playlist
		cursor    int
		innerW    int
		innerH    int
		colW      int
	}{
		{"basic", []store.Playlist{
			{ID: store.FavoritesPlaylistID, Name: "Favorites", TrackCount: 3},
			{ID: "p2", Name: "Late Night", TrackCount: 1234},
		}, 0, 60, 12, 2},
		{"selected-second", []store.Playlist{
			{ID: store.FavoritesPlaylistID, Name: "Favorites", TrackCount: 0},
			{ID: "p2", Name: "A very long playlist name here", TrackCount: 98765},
		}, 1, 36, 12, 4},
		{"narrow-count", []store.Playlist{
			{ID: "p1", Name: "短", TrackCount: 1234567},
		}, 0, 22, 8, 2},
	}
	profs := []termenv.Profile{termenv.TrueColor, termenv.ANSI256, termenv.ANSI, termenv.Ascii}
	for _, tc := range cases {
		for _, prof := range profs {
			lipgloss.SetColorProfile(prof)
			a := newGoldenApp(t)
			a.activeTab = tabPlaylist
			a.depth = playlistDepthList
			a.playlists = tc.playlists
			a.listCursor = tc.cursor
			a.plListMaxColW = tc.colW
			a.mqPlRow.SetText(tc.playlists[tc.cursor].Name)
			// Keep the collapsed status out of the comparison.
			a.currentTrack = nil
			got := a.renderPlaylistListLevel(tc.innerW, tc.innerH)
			want := legacyRenderPlaylistListLevel(a, tc.innerW, tc.innerH)
			if got != want {
				t.Errorf("case %s profile %s:\n got %q\nwant %q", tc.name, prof.Name(), got, want)
			}
		}
	}
}

// TestPlaylistListAsciiEmitsPlainRows verifies that in the colourless Ascii
// profile the playlist list panel contains no SGR escape sequences.
func TestPlaylistListAsciiEmitsPlainRows(t *testing.T) {
	oldProf := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProf) })
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() {
		SetLang(oldLang)
		setIconSet(oldIcons)
	})
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	lipgloss.SetColorProfile(termenv.Ascii)

	a := newGoldenApp(t)
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.playlists = []store.Playlist{
		{ID: store.FavoritesPlaylistID, Name: "Favorites", TrackCount: 3},
		{ID: "p2", Name: "Late Night", TrackCount: 1234},
	}
	a.listCursor = 1
	a.plListMaxColW = 2
	a.currentTrack = nil

	got := a.renderPlaylistListLevel(60, 12)
	if strings.Contains(got, "\x1b[") {
		t.Errorf("Ascii playlist list contains escape sequences: %q", got)
	}
}
