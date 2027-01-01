package tui

import (
	"os"
	"path/filepath"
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

func TestDuplicatesExportM3U(t *testing.T) {
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)
	lipgloss.SetColorProfile(termenv.Ascii)
	a := duplicateOverlayApp()
	a.handleKey(runeMsg("7"))
	cmd := a.handleDuplicatesKey(runeMsg("w"))
	if cmd == nil {
		t.Fatal("w in duplicates returned nil")
	}
	msg := cmd().(playlistExportedMsg)
	if msg.err != nil {
		t.Fatalf("export err = %v", msg.err)
	}
	wantPath := filepath.Join(dataHome, "music-tui", "exports", "Duplicates.m3u")
	if msg.path != wantPath {
		t.Fatalf("path = %q, want %q", msg.path, wantPath)
	}
	data, err := os.ReadFile(wantPath)
	if err != nil {
		t.Fatal(err)
	}
	// Green's best is d (WAV) and Blue's best is b (FLAC); display order is
	// Green then Blue.
	got := string(data)
	if !strings.HasPrefix(got, "#EXTM3U\n") || strings.Index(got, "/m/d.wav") > strings.Index(got, "/m/b.flac") || strings.Contains(got, "/m/c.mp3") || strings.Contains(got, "/m/a.mp3") {
		t.Fatalf("m3u = %q", got)
	}
	a.Update(msg)
	if !strings.Contains(a.statusMsg, wantPath) {
		t.Fatalf("status = %q", a.statusMsg)
	}
	// Filtered export only contains the displayed group.
	a.handleDuplicatesKey(runeMsg("/"))
	for _, ch := range "blue" {
		a.handleKey(runeMsg(string(ch)))
	}
	a.activeOvl = overlayDuplicates
	fmsg := a.handleDuplicatesKey(runeMsg("w"))().(playlistExportedMsg)
	if fmsg.err != nil {
		t.Fatalf("filtered export err = %v", fmsg.err)
	}
	if data, _ := os.ReadFile(fmsg.path); strings.Contains(string(data), "/m/d.wav") || !strings.Contains(string(data), "/m/b.flac") {
		t.Fatalf("filtered m3u = %q", string(data))
	}
	// The binding resolves only in the duplicates scope.
	if got, ok := registry.Resolve([]Scope{scopeLocalTracks, scopeGlobal}, runeMsg("w"), a); ok && got == actionDuplicatesExportM3U {
		t.Fatalf("w in track list resolved to duplicates export")
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Export duplicate report to M3U") {
		t.Fatal("README key table missing duplicates export action")
	}
}

func TestDuplicatesExportM3UEmptyReport(t *testing.T) {
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)
	lipgloss.SetColorProfile(termenv.Ascii)
	a := testApp(library.Track{ID: "a", Path: "/m/a.mp3", Title: "Solo", FileFormat: "MP3"})
	a.W, a.H = 100, 30
	a.searchInput = textinput.New()
	a.handleKey(runeMsg("7"))
	msg := a.handleDuplicatesKey(runeMsg("w"))().(playlistExportedMsg)
	if msg.err != nil {
		t.Fatalf("empty export err = %v", msg.err)
	}
	if data, _ := os.ReadFile(msg.path); string(data) != "#EXTM3U\n" {
		t.Fatalf("empty m3u = %q", string(data))
	}
}

func TestDuplicatesExportAllMembers(t *testing.T) {
	a := duplicateOverlayApp()
	lipgloss.SetColorProfile(termenv.Ascii)
	a.handleKey(runeMsg("7"))
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("W"), a); !ok || got != actionDuplicatesExportAllM3U {
		t.Fatalf("W in duplicates resolved to %q (ok=%v), want export all members", got, ok)
	}
	if got, ok := registry.Resolve([]Scope{scopeLocalTracks, scopeGlobal}, runeMsg("W"), a); ok && got == actionDuplicatesExportAllM3U {
		t.Fatalf("W in track list resolved to duplicates export all")
	}
	// Unfiltered: every member of both groups (Green group first, then Blue).
	all := a.duplicatesAllMemberTracks()
	gotIDs := ""
	for _, tr := range all {
		gotIDs += tr.ID
	}
	if gotIDs != "cdab" && gotIDs != "dcab" && gotIDs != "cdba" && gotIDs != "dcba" {
		t.Fatalf("all members = %q, want Green group then Blue group members", gotIDs)
	}
	if len(all) != 4 {
		t.Fatalf("all members len = %d, want 4", len(all))
	}
	// Export writes Duplicates all.m3u with all 4 tracks.
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)
	msg := a.handleDuplicatesKey(runeMsg("W"))().(playlistExportedMsg)
	if msg.err != nil {
		t.Fatalf("export err = %v", msg.err)
	}
	wantPath := filepath.Join(dataHome, "music-tui", "exports", "Duplicates all.m3u")
	if msg.path != wantPath {
		t.Fatalf("path = %q, want %q", msg.path, wantPath)
	}
	data, err := os.ReadFile(wantPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"/m/c.mp3", "/m/d.wav", "/m/a.mp3", "/m/b.flac"} {
		if !strings.Contains(string(data), p+"\n") {
			t.Fatalf("all-members m3u missing %s: %q", p, string(data))
		}
	}
	// Filtered export only includes the matching group's members.
	a.handleDuplicatesKey(runeMsg("/"))
	for _, ch := range "blue" {
		a.handleKey(runeMsg(string(ch)))
	}
	a.activeOvl = overlayDuplicates
	fmsg := a.handleDuplicatesKey(runeMsg("W"))().(playlistExportedMsg)
	if fmsg.err != nil {
		t.Fatalf("filtered export err = %v", fmsg.err)
	}
	if data, _ := os.ReadFile(fmsg.path); strings.Contains(string(data), "/m/c.mp3") || strings.Contains(string(data), "/m/d.wav") || !strings.Contains(string(data), "/m/a.mp3") || !strings.Contains(string(data), "/m/b.flac") {
		t.Fatalf("filtered all-members m3u = %q", string(data))
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Export all duplicate members to M3U") {
		t.Fatal("README key table missing duplicates all-members export action")
	}
}

func TestDuplicatesExportAllMembersEmpty(t *testing.T) {
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)
	lipgloss.SetColorProfile(termenv.Ascii)
	a := testApp(library.Track{ID: "a", Path: "/m/a.mp3", Title: "Solo", FileFormat: "MP3"})
	a.W, a.H = 100, 30
	a.searchInput = textinput.New()
	a.handleKey(runeMsg("7"))
	msg := a.handleDuplicatesKey(runeMsg("W"))().(playlistExportedMsg)
	if msg.err != nil {
		t.Fatalf("empty export err = %v", msg.err)
	}
	if data, _ := os.ReadFile(msg.path); string(data) != "#EXTM3U\n" {
		t.Fatalf("empty m3u = %q", string(data))
	}
}
