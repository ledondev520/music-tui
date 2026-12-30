package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestRenderFooterChipsMatchesAnsiStyled(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() { SetLang(oldLang); setIconSet(oldIcons) })
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)

	a := testApp()
	a.activeOvl = overlayQueue
	a.activeTab = tabLocal
	scopes := []Scope{scopeOverlayQueue, scopeOverlayHelp, scopeConfirm, scopeOverlaySettingsBrowse}
	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.ANSI256, termenv.ANSI, termenv.Ascii} {
		lipgloss.SetColorProfile(prof)
		for _, sc := range scopes {
			var sb strings.Builder
			sb.WriteString("  ")
			for _, h := range a.footerHints(sc) {
				sb.WriteString(ansiStyled("❮"+h.key+"❯", lavender, "", true))
				sb.WriteString(ansiStyled(" "+h.label+"  ", overlay0, "", false))
			}
			if got, want := a.renderFooterChips(sc), sb.String(); got != want {
				t.Errorf("%s scope %s: got %q want %q", prof.Name(), sc, got, want)
			}
		}
	}
}
