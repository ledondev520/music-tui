package tui

import (
	"fmt"
	"testing"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestSearchFilterChipMatchesLegacy(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() {
		SetLang(oldLang)
		setIconSet(oldIcons)
	})
	setIconSet(iconSetNerdFont)

	for _, lang := range []Lang{LangEN, LangZH} {
		SetLang(lang)
		for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.Ascii, termenv.ANSI256, termenv.ANSI} {
			lipgloss.SetColorProfile(prof)
			for _, q := range []string{"blue", "专辑 2020", "a:b c"} {
				a := &App{
					W: 80, H: 24,
					searchInput: textinput.New(),
				}
				got := a.searchFilterChip(q)
				want := ansiStyled("  "+fmt.Sprintf(T("search_filter_active"), q), yellow, "", true) +
					" " + a.renderChip(actionClearFilter)
				if got != want {
					t.Fatalf("%v %s q=%q:\n got %q\nwant %q", lang, prof.Name(), q, got, want)
				}
			}
		}
	}
}
