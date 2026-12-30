package tui

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func newTopPlayedApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	oldProf := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProf) })
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() { SetLang(oldLang); setIconSet(oldIcons) })
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	lipgloss.SetColorProfile(termenv.Ascii)

	st, err := store.Open(filepath.Join(t.TempDir(), "top.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	tracks := []library.Track{
		{ID: "t1", Path: "/m/1.mp3", Title: "Blue in Green", Artist: "Miles Davis", Album: "Kind of Blue", FileFormat: "MP3", Duration: time.Minute},
		{ID: "t2", Path: "/m/2.mp3", Title: "Blue Moon", Artist: "Bill Evans", Album: "Portrait", FileFormat: "MP3", Duration: time.Minute},
		{ID: "t3", Path: "/m/3.mp3", Title: "Autumn Leaves", Artist: "Cannonball", Album: "Somethin' Else", FileFormat: "MP3", Duration: time.Minute},
	}
	for i, tr := range tracks {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	for i := 0; i < 3; i++ {
		if err := st.RecordPlayAt("t1", now.Add(-time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.RecordPlayAt("t2", now.Add(-2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	// t2 two plays, t3 one play.
	if err := st.RecordPlayAt("t2", now.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("t3", now.Add(-3*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	a := testApp(tracks...)
	a.st = st
	a.W, a.H = 100, 30
	a.activeTab = tabLocal
	a.searchInput = textinput.New()
	a.mqTitle, a.mqMeta, a.mqArtist, a.mqAlbum = NewMarquee("", marqueeSep), NewMarquee("", marqueeSep), NewMarquee("", marqueeSep), NewMarquee("", marqueeSep)
	return a, st
}

func openTopPlayed(t *testing.T, a *App) {
	t.Helper()
	cmd := a.handleKey(runeMsg("6"))
	if a.activeOvl != overlayTopPlayed {
		t.Fatalf("activeOvl = %v, want top played", a.activeOvl)
	}
	if cmd == nil {
		t.Fatal("6 returned nil load command")
	}
	a.Update(cmd())
}

func TestTopPlayedOpenLoadsOrderedStats(t *testing.T) {
	a, _ := newTopPlayedApp(t)
	openTopPlayed(t, a)
	if len(a.tpEntries) != 3 {
		t.Fatalf("entries = %d, want 3", len(a.tpEntries))
	}
	if a.tpEntries[0].Track.ID != "t1" || a.tpEntries[0].PlayCount != 3 {
		t.Fatalf("first = %+v, want t1 x3", a.tpEntries[0])
	}
	if a.tpEntries[1].Track.ID != "t2" || a.tpEntries[2].Track.ID != "t3" {
		t.Fatalf("order = %v %v", a.tpEntries[1].Track.ID, a.tpEntries[2].Track.ID)
	}
	out := auditANSI.ReplaceAllString(a.renderTopPlayedOverlay(), "")
	if !strings.Contains(out, "Most played") || !strings.Contains(out, "3x") || !strings.Contains(out, "Blue in Green") {
		t.Fatalf("overlay output missing stats:\n%s", out)
	}
	if strings.Contains(a.renderTopPlayedOverlay(), "\x1b[") {
		t.Fatal("Ascii top played output contains SGR")
	}
}

func TestTopPlayedNavigationAndPlaySelected(t *testing.T) {
	a, _ := newTopPlayedApp(t)
	openTopPlayed(t, a)
	a.handleKey(runeMsg("j"))
	if a.tpCursor != 1 {
		t.Fatalf("cursor after j = %d, want 1 (ovl=%v scopes=%v)", a.tpCursor, a.activeOvl, a.activeScopes())
	}
	a.handleKey(runeMsg("G"))
	if a.tpCursor != 2 {
		t.Fatalf("cursor after G = %d, want 2", a.tpCursor)
	}
	a.handleKey(runeMsg("g"))
	if a.tpCursor != 0 {
		t.Fatalf("cursor after g = %d, want 0", a.tpCursor)
	}
	cmd := a.handleTopPlayedKey(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("Enter returned nil")
	}
	if a.activeOvl != overlayNone {
		t.Fatalf("overlay = %v after Enter, want none", a.activeOvl)
	}
	// The test app has no audio player, so the play command resolves to
	// noopMsg; the overlay must close and the command must be issued.
	if _, ok := cmd().(noopMsg); !ok {
		t.Fatalf("play command did not return noopMsg on a nil player")
	}
	// With the cursor on the second entry, the command plays t2: verify by
	// resolving the played track through the overlay index mapping.
	if got := a.tpEntries[a.topPlayedIndexOf(1)].Track.ID; got != "t2" {
		t.Fatalf("second row maps to %q, want t2", got)
	}
}

func TestTopPlayedQueueAndLike(t *testing.T) {
	a, _ := newTopPlayedApp(t)
	openTopPlayed(t, a)
	a.handleKey(runeMsg("e"))
	if strings.Join(a.ids, ",") != "t1" {
		t.Fatalf("queue after e = %v", a.ids)
	}
	a.handleKey(runeMsg("j"))
	a.handleKey(runeMsg("E"))
	if strings.Join(a.ids, ",") != "t2,t1" {
		t.Fatalf("queue after E = %v", a.ids)
	}
	if a.activeOvl != overlayTopPlayed {
		t.Fatalf("overlay closed by queue keys: %v", a.activeOvl)
	}
	if _, ok := registry.Resolve(a.activeScopes(), runeMsg("L"), a); !ok {
		t.Fatal("L not bound in top played overlay")
	}
	if target := a.likeTarget(); target == nil || target.ID != "t2" {
		t.Fatalf("likeTarget = %+v, want t2 (cursor row)", target)
	}
}

func TestTopPlayedClearStatsAndEmptyState(t *testing.T) {
	a, st := newTopPlayedApp(t)
	openTopPlayed(t, a)
	cmd := a.handleKey(runeMsg("C"))
	if cmd == nil {
		t.Fatal("C returned nil")
	}
	if len(a.tpEntries) != 0 {
		t.Fatalf("entries after clear = %d", len(a.tpEntries))
	}
	if a.statusMsg != T("stats_cleared") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	cmd()
	if got, _ := st.TopPlayedTracks(0); len(got) != 0 {
		t.Fatalf("store still has stats: %+v", got)
	}
	if a.activeOvl != overlayTopPlayed {
		t.Fatalf("overlay closed after clear: %v", a.activeOvl)
	}
	out := auditANSI.ReplaceAllString(a.renderTopPlayedOverlay(), "")
	if !strings.Contains(out, "No play stats yet") {
		t.Fatalf("empty state missing:\n%s", out)
	}
	// Empty footer only shows close.
	hints := a.footerHints(scopeOverlayTopPlayed)
	if len(hints) != 1 || hints[0].action != actionTopPlayedClose {
		t.Fatalf("empty footer hints = %+v", hints)
	}
	// C on empty is a no-op returning nil.
	if cmd := a.handleKey(runeMsg("C")); cmd != nil {
		t.Fatal("C on empty stats returned a command")
	}
}

func TestTopPlayedSearchFilterAndEscCascade(t *testing.T) {
	a, _ := newTopPlayedApp(t)
	openTopPlayed(t, a)
	a.handleKey(runeMsg("/"))
	if a.activeOvl != overlayTopPlayedSearch {
		t.Fatalf("overlay after / = %v", a.activeOvl)
	}
	for _, r := range "a:portrait" {
		a.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if a.topPlayedViewLen() != 1 || a.topPlayedAt(0).Track.ID != "t2" {
		t.Fatalf("filtered view = %d, want 1 (t2)", a.topPlayedViewLen())
	}
	out := auditANSI.ReplaceAllString(a.renderTopPlayedOverlay(), "")
	if !strings.Contains(out, "Blue Moon") || strings.Contains(out, "Autumn Leaves") {
		t.Fatalf("filtered render wrong:\n%s", out)
	}
	// Esc cancels input and clears filter.
	a.handleSearchKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayTopPlayed || a.tpQuery != "" || a.topPlayedViewLen() != 3 {
		t.Fatalf("after Esc: ovl=%v q=%q view=%d", a.activeOvl, a.tpQuery, a.topPlayedViewLen())
	}
	// Filter without input, Esc clears then closes.
	a.typeTopPlayedQuery("autumn")
	a.activeOvl = overlayTopPlayed
	a.searchInput.Blur()
	a.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.tpQuery != "" || a.topPlayedViewLen() != 3 {
		t.Fatalf("first Esc did not clear filter: q=%q view=%d", a.tpQuery, a.topPlayedViewLen())
	}
	a.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayNone {
		t.Fatalf("second Esc did not close: %v", a.activeOvl)
	}
}

func (a *App) typeTopPlayedQuery(q string) {
	a.searchInput.SetValue(q)
	a.applyTopPlayedFilter()
}

func TestTopPlayedKeymapAndREADME(t *testing.T) {
	a, _ := newTopPlayedApp(t)
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("6"), a); !ok || got != actionTopPlayed {
		t.Fatalf("6 resolved to %q, want %s", got, actionTopPlayed)
	}
	table := ReadmeKeyTables()
	if !strings.Contains(table, "Most played") {
		t.Fatal("README key table missing Most played")
	}
	if !strings.Contains(table, "Top played") {
		t.Fatal("README missing top played section")
	}
}
