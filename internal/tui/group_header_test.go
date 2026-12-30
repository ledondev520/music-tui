package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/library"
)

func TestRenderGroupListHeaderMatchesLegacy(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })

	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() {
		SetLang(oldLang)
		setIconSet(oldIcons)
	})
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)

	groups := []trackGroup{
		{Title: "Album A", Subtitle: "Artist A", IDs: []string{"a", "b"}},
		{Title: "Album B", Subtitle: "Artist B", IDs: []string{"c"}},
	}
	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.Ascii, termenv.ANSI256, termenv.ANSI} {
		lipgloss.SetColorProfile(prof)
		for _, w := range []int{20, 40, 60, 100} {
			a := &App{
				W: w + 2, H: 30,
				searchInput: textinput.New(),
				LibraryState: LibraryState{
					tracks:         []library.Track{{ID: "a", Title: "x"}, {ID: "b", Title: "y"}, {ID: "c", Title: "z"}},
					view:           libraryViewAlbums,
					albumGroups:    groups,
					albumGroupMaxN: 2,
				},
			}
			a.rebuildGroups()
			ng := len(a.activeGroups())
			out := a.renderGroupList(w, 10)
			title := ansiStyled(iconWithSpace(iconAlbum())+T("library_title")+" · "+T("library_view_albums"), lavender, "", true)
			count := ansiStyled(fmt.Sprintf("  "+T("library_count"), ng), overlay0, "", false)
			wantHeader := clipToWidth(title+count, w)
			if !strings.Contains(out, wantHeader) {
				t.Fatalf("%s w=%d header mismatch:\n got %q\nwant %q", prof.Name(), w, out, wantHeader)
			}
		}
	}
}
