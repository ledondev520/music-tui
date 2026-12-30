package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/store"
)

// TestRenderPlaylistAddPanelHeaderRows checks the direct header and search
// prompt writer against the legacy styled construction across profiles.
func TestRenderPlaylistAddPanelHeaderRows(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })

	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() {
		SetLang(oldLang)
		setIconSet(oldIcons)
	})
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)

	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.Ascii, termenv.ANSI256, termenv.ANSI} {
		lipgloss.SetColorProfile(prof)
		for _, w := range []int{20, 40, 70} {
			a := &App{
				W: w + 2, H: 30,
				searchInput:  textinput.New(),
				OverlayState: OverlayState{addInput: textinput.New()},
				PlaylistState: PlaylistState{
					playlists:  []store.Playlist{{ID: "p1", Name: "My List"}},
					listCursor: 0,
				},
			}
			got := a.renderPlaylistAddPanel(w, 20)

			// Legacy header rows.
			pl := a.currentPlaylist()
			title := ansiStyled(
				iconWithSpace(iconPlaylist())+T("playlist_header")+
					breadcrumbSep()+a.playlistDisplayName(pl), lavender, "", true)
			backHint := ansiStyled("  "+T("playlist_back_hint"), overlay0, "", false)
			header := clipToWidth(title+backHint, w)
			prompt := ansiStyled(iconSearch()+" ", yellow, "", true)
			row := clipToWidth(prompt+a.addInput.View(), w)
			if !strings.Contains(got, header) {
				t.Fatalf("%s w=%d header mismatch:\n got %q\nwant %q", prof.Name(), w, got, header)
			}
			if !strings.Contains(got, row) {
				t.Fatalf("%s w=%d search row mismatch:\n got %q\nwant %q", prof.Name(), w, got, row)
			}
		}
	}
}
