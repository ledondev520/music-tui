package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// TestRenderPlaylistListHeaderMatchesLegacy checks the directly written
// playlist-list header row against the styled construction across profiles.
func TestRenderPlaylistListHeaderMatchesLegacy(t *testing.T) {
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
		for _, w := range []int{20, 40, 60} {
			a := &App{
				W: w + 2, H: 12,
				searchInput: textinput.New(),
			}
			out := a.renderPlaylistListLevel(w, 10)
			title := ansiStyled(iconWithSpace(iconPlaylist())+T("playlist_header"), lavender, "", true)
			want := clipToWidth(title, w)
			if !strings.Contains(out, want) {
				t.Fatalf("%s w=%d header mismatch:\n got %q\nwant %q", prof.Name(), w, out, want)
			}
		}
	}
}
