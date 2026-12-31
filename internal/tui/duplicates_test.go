package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/library"
)

func duplicateOverlayApp() *App {
	oldProf := lipgloss.ColorProfile()
	_ = oldProf
	a := testApp(
		library.Track{ID: "a", Path: "/m/a.mp3", Title: "Blue", Artist: "Miles", Album: "Kind", FileFormat: "MP3", Duration: time.Minute},
		library.Track{ID: "b", Path: "/m/b.flac", Title: "Blue", Artist: "Miles", Album: "Kind", FileFormat: "FLAC", Duration: time.Minute},
		library.Track{ID: "c", Path: "/m/c.mp3", Title: "Green", Artist: "Bill", Album: "Portrait", FileFormat: "MP3", Duration: time.Minute},
		library.Track{ID: "d", Path: "/m/d.wav", Title: "Green", Artist: "Bill", Album: "Portrait", FileFormat: "WAV", Duration: time.Minute},
		library.Track{ID: "e", Path: "/m/e.mp3", Title: "Solo", Artist: "Cannonball", Album: "Else", FileFormat: "MP3", Duration: time.Minute},
	)
	a.W, a.H = 100, 30
	a.searchInput = textinput.New()
	a.mqRow = NewMarquee("", marqueeSep)
	return a
}

func TestDuplicatesOpenBuildsSortedGroups(t *testing.T) {
	a := duplicateOverlayApp()
	lipgloss.SetColorProfile(termenv.Ascii)
	a.handleKey(runeMsg("7"))
	a.handleDuplicatesKey(runeMsg("j"))
	a.handleDuplicatesKey(runeMsg("k"))
	if a.activeOvl != overlayDuplicates {
		t.Fatalf("activeOvl = %v, want duplicates overlay", a.activeOvl)
	}
	if len(a.dupGroups) != 2 {
		t.Fatalf("dupGroups = %d, want 2", len(a.dupGroups))
	}
	if a.dupGroups[0].Tracks[0].Title != "Green" || a.dupGroups[1].Tracks[0].Title != "Blue" {
		t.Fatalf("group order = %q, %q", a.dupGroups[0].Tracks[0].Title, a.dupGroups[1].Tracks[0].Title)
	}
	if a.dupGroups[1].Tracks[a.dupGroups[1].BestIndex].ID != "b" {
		t.Fatalf("blue best = %s, want b (FLAC)", a.dupGroups[1].Tracks[a.dupGroups[1].BestIndex].ID)
	}
	out := a.renderDuplicatesOverlay()
	for _, want := range []string{"Duplicates", "Miles · Kind · Blue", "2x FLAC", "Bill · Portrait · Green", "2x WAV"} {
		if !strings.Contains(out, want) {
			t.Fatalf("overlay output missing %q:\n%s", want, out)
		}
	}
}

func TestDuplicatesEmptyAndFilter(t *testing.T) {
	a := testApp(library.Track{ID: "a", Path: "/m/a.mp3", Title: "Solo", FileFormat: "MP3"})
	a.W, a.H = 100, 30
	a.searchInput = textinput.New()
	lipgloss.SetColorProfile(termenv.Ascii)
	a.handleKey(runeMsg("7"))
	if len(a.dupGroups) != 0 {
		t.Fatalf("dupGroups = %d, want 0", len(a.dupGroups))
	}
	if out := a.renderDuplicatesOverlay(); !strings.Contains(out, "No duplicate tracks") {
		t.Fatalf("empty overlay missing message:\n%s", out)
	}
	a.handleKey(runeMsg("esc"))
	if a.activeOvl != overlayNone {
		t.Fatalf("esc did not close empty overlay: %v", a.activeOvl)
	}

	b := duplicateOverlayApp()
	lipgloss.SetColorProfile(termenv.Ascii)
	b.handleKey(runeMsg("7"))
	b.handleKey(runeMsg("/"))
	for _, ch := range "green" {
		b.handleKey(runeMsg(string(ch)))
	}
	if b.duplicatesViewLen() != 1 || b.dupGroups[b.duplicatesIndexOf(0)].Tracks[0].Title != "Green" {
		t.Fatalf("filtered view = %d", b.duplicatesViewLen())
	}
	// Esc inside search cancels search and restores the full list.
	b.handleKey(runeMsg("esc"))
	if b.activeOvl != overlayDuplicates || b.dupQuery != "" || b.duplicatesViewLen() != 2 {
		t.Fatalf("after search cancel: ovl=%v query=%q view=%d", b.activeOvl, b.dupQuery, b.duplicatesViewLen())
	}
	b.handleKey(runeMsg("esc"))
	if b.activeOvl != overlayNone {
		t.Fatalf("esc did not close overlay: %v", b.activeOvl)
	}
}

func TestDuplicatesQueueAndPlayActions(t *testing.T) {
	a := duplicateOverlayApp()
	lipgloss.SetColorProfile(termenv.Ascii)
	a.W, a.H = 100, 30
	a.searchInput = textinput.New()
	lipgloss.SetColorProfile(termenv.Ascii)
	a.handleKey(runeMsg("7"))
	// Cursor is on the Green group (first row); append all members.
	a.handleKey(runeMsg("e"))
	if got := strings.Join(a.ids, ","); got != "c,d" {
		t.Fatalf("queue after e = %q, want c,d", got)
	}
	if !strings.Contains(a.statusMsg, "2") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	// Insert next puts both at the front.
	a.handleKey(runeMsg("E"))
	if got := strings.Join(a.ids, ","); got != "c,d" {
		t.Fatalf("queue after E (dup) = %q, want unchanged", got)
	}
	a.handleKey(runeMsg("j"))
	a.handleKey(runeMsg("E"))
	if got := strings.Join(a.ids, ","); got != "a,b,c,d" {
		t.Fatalf("queue after E = %q, want a,b,c,d", got)
	}
	// Enter on the Blue group closes the overlay and plays its best member.
	cmd := a.handleKey(runeMsg("enter"))
	if a.activeOvl != overlayNone {
		t.Fatalf("enter did not close overlay: %v", a.activeOvl)
	}
	if cmd == nil {
		t.Fatal("enter on duplicate group returned nil command")
	}
}

func TestDuplicatesKeymapReadmeAndFooter(t *testing.T) {
	a := duplicateOverlayApp()
	lipgloss.SetColorProfile(termenv.Ascii)
	got, ok := registry.Resolve(a.activeScopes(), runeMsg("7"), a)
	if !ok || got != actionDuplicatesOpen {
		t.Fatalf("7 resolved to %q, want %s", got, actionDuplicatesOpen)
	}
	a.handleKey(runeMsg("7"))
	for key, want := range map[string]ActionID{
		"enter": actionDuplicatesPlaySel,
		"e":     actionDuplicatesQueueAppend,
		"E":     actionDuplicatesQueueInsert,
		"esc":   actionDuplicatesClose,
		"/":     actionSearch,
	} {
		got, ok := registry.Resolve(a.activeScopes(), runeMsg(key), a)
		if !ok || got != want {
			t.Fatalf("overlay %s resolved to %q, want %s", key, got, want)
		}
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Duplicate report") {
		t.Fatal("README key table missing Duplicate report")
	}
	if hints := a.footerHints(scopeOverlayDuplicates); len(hints) == 0 || hints[len(hints)-1].key != "Esc" {
		t.Fatalf("duplicates footer hints = %+v", hints)
	}
}
