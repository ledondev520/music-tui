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

func TestDuplicatesOverlayCursorActions(t *testing.T) {
	a := duplicateOverlayApp()
	lipgloss.SetColorProfile(termenv.Ascii)
	a.handleKey(runeMsg("7"))
	for key, want := range map[string]ActionID{
		"a": actionAddToPlaylist,
		"i": actionTrackInfo,
		"L": actionLike,
		"c": actionJumpPlaying,
	} {
		got, ok := registry.Resolve(a.activeScopes(), runeMsg(key), a)
		if !ok || got != want {
			t.Fatalf("overlay %s resolved to %q, want %s", key, got, want)
		}
	}
	// Group order: Green (Bill, best d WAV) first, then Blue (Miles, best b FLAC).
	if target := a.likeTarget(); target == nil || target.ID != "d" {
		t.Fatalf("likeTarget = %+v, want d (best of first group)", target)
	}
	if target := a.infoTarget(); target == nil || target.ID != "d" {
		t.Fatalf("infoTarget = %+v, want d", target)
	}
	// L toggles favorite and keeps the overlay open.
	a.handleKey(runeMsg("L"))
	if a.activeOvl != overlayDuplicates {
		t.Fatalf("like closed overlay: %v", a.activeOvl)
	}
	// i opens info for the best member.
	a.handleKey(runeMsg("i"))
	if a.activeOvl != overlayInfo || a.infoOverlayTrackID != "d" {
		t.Fatalf("info: ovl=%v id=%q", a.activeOvl, a.infoOverlayTrackID)
	}
	a.handleKey(runeMsg("esc"))
	if a.activeOvl != overlayNone {
		t.Fatalf("esc did not close info: %v", a.activeOvl)
	}

	// c jumps to the group containing the playing track (b is in the Blue group, row 1).
	b := duplicateOverlayApp()
	lipgloss.SetColorProfile(termenv.Ascii)
	b.handleKey(runeMsg("7"))
	playing := library.Track{ID: "b", Path: "/m/b.flac", Title: "Blue"}
	b.currentTrack = &playing
	b.handleKey(runeMsg("c"))
	if b.dupCursor != 1 {
		t.Fatalf("cursor after c = %d, want 1", b.dupCursor)
	}
	// A track in no duplicate group shows a status and keeps the cursor.
	solo := library.Track{ID: "e", Path: "/m/e.mp3", Title: "Solo"}
	b.currentTrack = &solo
	b.statusMsg = ""
	b.handleKey(runeMsg("c"))
	if b.dupCursor != 1 || b.statusMsg != T("track_not_in_list") {
		t.Fatalf("c on unlisted: cursor=%d status=%q", b.dupCursor, b.statusMsg)
	}
	b.currentTrack = nil
	b.statusMsg = ""
	b.handleKey(runeMsg("c"))
	if b.statusMsg != T("no_track_selected") {
		t.Fatalf("c with no track: status=%q", b.statusMsg)
	}

	// a opens the add-to-playlist overlay for the best member of the selected group.
	c := duplicateOverlayApp()
	lipgloss.SetColorProfile(termenv.Ascii)
	c.handleKey(runeMsg("7"))
	c.handleKey(runeMsg("j"))
	cmd := c.handleDuplicatesKey(runeMsg("a"))
	if c.activeOvl != overlayAddToPlaylist || c.ovlTrackID != "b" {
		t.Fatalf("a: ovl=%v id=%q, want add overlay for b", c.activeOvl, c.ovlTrackID)
	}
	if cmd != nil {
		_ = cmd()
	}
	// The actions also work from the search input.
	d := duplicateOverlayApp()
	lipgloss.SetColorProfile(termenv.Ascii)
	d.handleKey(runeMsg("7"))
	d.handleKey(runeMsg("/"))
	for _, ch := range "green" {
		d.handleKey(runeMsg(string(ch)))
	}
	if got := d.likeTarget(); got == nil || got.ID != "d" {
		t.Fatalf("search-scope likeTarget = %+v, want d", got)
	}
	// Enter in the search input plays the best member (d) and closes.
	if cmd := d.handleKey(runeMsg("enter")); cmd == nil || d.activeOvl != overlayNone {
		t.Fatalf("enter in duplicates search: cmd=%v ovl=%v", cmd, d.activeOvl)
	}
}
