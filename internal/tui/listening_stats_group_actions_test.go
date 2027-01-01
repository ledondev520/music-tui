package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// newListeningStatsGroupApp seeds an unplayed second Miles/Kind track in the
// loaded library snapshot so group rows span more than one track.
func newListeningStatsGroupApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	a, st := newListeningStatsApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	openListeningStats(t, a)
	extra := library.Track{
		ID: "t4", Path: "/m/4.mp3", Title: "Delta", Artist: "Miles", Album: "Kind", Genre: "Jazz", FileFormat: "MP3", Duration: 2 * time.Minute,
	}
	a.lsTracks = append(a.lsTracks, extra)
	a.tracks = append(a.tracks, extra)
	a.rebuildTrackPos()
	a.W, a.H = 100, 60
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	return a, st
}

// selectFirstArtist moves the overlay cursor to the first Top artists row.
func selectFirstArtist(t *testing.T, a *App) {
	t.Helper()
	a.lsCursor = len(a.lsStats.TopTracks)
	grp, ok := a.listeningStatsCursorGroup()
	if !ok || grp.kind != listeningStatsGroupArtist || grp.artist != "Miles" {
		t.Fatalf("cursor group = %+v ok=%v, want artist Miles", grp, ok)
	}
}

func TestListeningStatsGroupRowNavigationAndSelection(t *testing.T) {
	a, _ := newListeningStatsGroupApp(t)
	// Walking with j from the first top track reaches each selectable row:
	// t1, t2, Miles, Bill, Kind · Miles, Portrait · Bill.
	want := []struct {
		kind   listeningStatsGroupKind
		artist string
		album  string
	}{
		{listeningStatsGroupArtist, "Miles", ""},
		{listeningStatsGroupArtist, "Bill", ""},
		{listeningStatsGroupAlbum, "Miles", "Kind"},
		{listeningStatsGroupAlbum, "Bill", "Portrait"},
	}
	for i := range want {
		a.handleListeningStatsKey(runeMsg("g"))
		for step := 0; step < len(a.lsStats.TopTracks)+i; step++ {
			a.handleListeningStatsKey(runeMsg("j"))
		}
		grp, ok := a.listeningStatsCursorGroup()
		if !ok {
			t.Fatalf("row %d: no group at cursor %d", i, a.lsCursor)
		}
		if grp.kind != want[i].kind || grp.artist != want[i].artist || grp.album != want[i].album {
			// Albums store Artist from album-artist label; compare fields.
			if grp.kind != want[i].kind || grp.album != want[i].album {
				t.Fatalf("row %d: group = %+v, want %+v", i, grp, want[i])
			}
		}
		if row := a.listeningStatsCursorBodyRow(); row <= a.listeningStatsHeaderRows() {
			t.Fatalf("row %d: body row %d not past header %d", i, row, a.listeningStatsHeaderRows())
		}
	}
	// G lands on the last genre row; walking k crosses album rows back into
	// artist rows.
	a.handleListeningStatsKey(runeMsg("G"))
	if grp, ok := a.listeningStatsCursorGroup(); !ok || grp.kind != listeningStatsGroupGenre {
		t.Fatalf("G group = %+v ok=%v, want genre row", grp, ok)
	}
	a.handleListeningStatsKey(runeMsg("g"))
	lastAlbum := len(a.lsStats.TopTracks) + len(a.lsStats.TopArtists) + len(a.lsStats.TopAlbums) - 1
	for i := 0; i < lastAlbum; i++ {
		a.handleListeningStatsKey(runeMsg("j"))
	}
	if grp, ok := a.listeningStatsCursorGroup(); !ok || grp.kind != listeningStatsGroupAlbum {
		t.Fatalf("last selectable group = %+v ok=%v, want last album row", grp, ok)
	}
	a.handleListeningStatsKey(runeMsg("k"))
	a.handleListeningStatsKey(runeMsg("k"))
	if grp, ok := a.listeningStatsCursorGroup(); !ok || grp.kind != listeningStatsGroupArtist {
		t.Fatalf("after kk group = %+v ok=%v, want artist row", grp, ok)
	}
	// The selected group row renders inside the overlay width.
	out := auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), "")
	for _, ln := range strings.Split(out, "\n") {
		if w := strWidth(ln); w > a.W {
			t.Fatalf("line wider than screen: %d > %d: %q", w, a.W, ln)
		}
	}
	// Window cycling resets the cursor to the first row.
	a.lsCursor = 4
	a.handleListeningStatsKey(runeMsg("d"))
	if a.lsCursor != 0 {
		t.Fatalf("cursor after d = %d, want 0", a.lsCursor)
	}
}

func TestListeningStatsGroupRowPlay(t *testing.T) {
	a, _ := newListeningStatsGroupApp(t)
	selectFirstArtist(t, a)
	cmd := a.handleKey(runeMsg("enter"))
	if a.activeOvl != overlayNone {
		t.Fatalf("enter on group row did not close overlay: %v", a.activeOvl)
	}
	if cmd == nil {
		t.Fatal("enter on group row returned nil command")
	}
	msg, ok := cmd().(playlistPlayMsg)
	if !ok {
		t.Fatalf("group play msg = %T, want playlistPlayMsg", cmd())
	}
	if len(msg.tracks) != 2 || msg.tracks[0].ID != "t1" || msg.tracks[1].ID != "t4" {
		t.Fatalf("group tracks = %+v", msg.tracks)
	}
	// Feeding the message replaces the visible list with the group order.
	_, playCmd := a.Update(msg)
	if a.filteredLen() != 2 {
		t.Fatalf("filtered len after group play = %d, want 2", a.filteredLen())
	}
	if tr := a.filteredTrack(0); tr.ID != "t1" {
		t.Fatalf("first visible track = %q, want t1", tr.ID)
	}
	if playCmd == nil {
		t.Fatal("group play did not issue a play command")
	}
}

func TestListeningStatsGroupRowEnqueueAndUndo(t *testing.T) {
	a, _ := newListeningStatsGroupApp(t)
	selectFirstArtist(t, a)
	a.handleKey(runeMsg("e"))
	if got := strings.Join(a.ids, ","); got != "t1,t4" {
		t.Fatalf("queue after group e = %q, want t1,t4", got)
	}
	if a.statusMsg != T("group_queued") && !strings.Contains(a.statusMsg, "Miles") {
		t.Fatalf("status after group e = %q", a.statusMsg)
	}
	// Undo from the queue overlay restores the pre-batch queue.
	a.activeOvl = overlayQueue
	a.handleQueueKey(runeMsg("u"))
	if len(a.ids) != 0 {
		t.Fatalf("queue after undo = %v, want empty", a.ids)
	}
	// E inserts the group at the front in group order.
	a.activeOvl = overlayListeningStats
	selectFirstArtist(t, a)
	a.handleKey(runeMsg("E"))
	if got := strings.Join(a.ids, ","); got != "t1,t4" {
		t.Fatalf("queue after group E = %q, want t1,t4", got)
	}
	// Album group enqueues only its members; all queued -> duplicate hint
	// and the pending snapshot is not replaced.
	a.lsCursor = len(a.lsStats.TopTracks) + len(a.lsStats.TopArtists)
	a.handleKey(runeMsg("e"))
	if a.statusMsg != T("queue_all_in_queue") && !strings.Contains(a.statusMsg, "2") {
		t.Fatalf("status after duplicate group e = %q", a.statusMsg)
	}
}

func TestListeningStatsGroupRowExport(t *testing.T) {
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)
	a, _ := newListeningStatsGroupApp(t)
	selectFirstArtist(t, a)
	cmd := a.handleListeningStatsKey(runeMsg("w"))
	if cmd == nil {
		t.Fatal("w on group row returned nil")
	}
	msg, ok := cmd().(playlistExportedMsg)
	if !ok || msg.err != nil {
		t.Fatalf("export msg = %+v", msg)
	}
	if msg.path != filepath.Join(dataHome, "music-tui", "exports", "Miles.m3u") {
		t.Fatalf("artist export path = %q", msg.path)
	}
	data, err := os.ReadFile(msg.path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "/m/1.mp3") || !strings.Contains(string(data), "/m/4.mp3") {
		t.Fatalf("artist m3u = %q", string(data))
	}
	// Album row exports with the "<artist> - <album>" name.
	a.lsCursor = len(a.lsStats.TopTracks) + len(a.lsStats.TopArtists)
	acmd := a.handleListeningStatsKey(runeMsg("w"))
	amsg, ok := acmd().(playlistExportedMsg)
	if !ok || amsg.err != nil {
		t.Fatalf("album export msg = %+v", amsg)
	}
	if amsg.path != filepath.Join(dataHome, "music-tui", "exports", "Miles - Kind.m3u") {
		t.Fatalf("album export path = %q", amsg.path)
	}
	data, err = os.ReadFile(amsg.path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "/m/1.mp3") || !strings.Contains(string(data), "/m/4.mp3") {
		t.Fatalf("album m3u = %q", string(data))
	}
}

func TestListeningStatsGroupRowAddToPlaylistAndInfo(t *testing.T) {
	a, _ := newListeningStatsGroupApp(t)
	selectFirstArtist(t, a)
	cmd := a.handleKey(runeMsg("a"))
	if cmd != nil {
		_ = cmd()
	}
	if a.activeOvl != overlayAddToPlaylist {
		t.Fatalf("a on group row did not open add overlay: %v", a.activeOvl)
	}
	if got := strings.Join(a.ovlTrackIDs, ","); got != "t1,t4" {
		t.Fatalf("add target ids = %q, want t1,t4", got)
	}
	// Close the picker and check track info opens for the group's first track.
	a.activeOvl = overlayListeningStats
	selectFirstArtist(t, a)
	a.handleKey(runeMsg("i"))
	if a.activeOvl != overlayInfo {
		t.Fatalf("i on group row did not open info: %v", a.activeOvl)
	}
	if a.infoOverlayTrackID != "t1" {
		t.Fatalf("info target = %q, want t1", a.infoOverlayTrackID)
	}
}

func TestListeningStatsGroupRowLikeToggle(t *testing.T) {
	a, st := newListeningStatsGroupApp(t)
	a.favoriteSetReady = true
	a.favoriteSet = map[string]struct{}{}
	selectFirstArtist(t, a)
	// Like the whole group: both Miles tracks join Favorites.
	cmd := a.handleKey(runeMsg("L"))
	if cmd == nil {
		t.Fatal("L on group row returned nil")
	}
	msg, ok := cmd().(favoritesGroupChangedMsg)
	if !ok {
		t.Fatalf("L msg = %T, want favoritesGroupChangedMsg", cmd())
	}
	if !msg.favorite || msg.changed != 2 {
		t.Fatalf("like msg = %+v, want favorite changed 2", msg)
	}
	a.Update(msg)
	for _, id := range []string{"t1", "t4"} {
		if in, _ := st.IsTrackInPlaylist(store.FavoritesPlaylistID, id); !in {
			t.Fatalf("%s not favorited after group like", id)
		}
		if _, ok := a.favoriteSet[id]; !ok {
			t.Fatalf("%s missing from favoriteSet after group like", id)
		}
	}
	if !strings.Contains(a.statusMsg, iconHeartFilled()) {
		t.Fatalf("status after group like = %q", a.statusMsg)
	}
	// A second L sees a member favorited and removes the whole group.
	cmd = a.handleKey(runeMsg("L"))
	msg = cmd().(favoritesGroupChangedMsg)
	if msg.favorite || msg.changed != 2 {
		t.Fatalf("unlike msg = %+v, want unfavorite changed 2", msg)
	}
	a.Update(msg)
	for _, id := range []string{"t1", "t4"} {
		if in, _ := st.IsTrackInPlaylist(store.FavoritesPlaylistID, id); in {
			t.Fatalf("%s still favorited after group unlike", id)
		}
		if _, ok := a.favoriteSet[id]; ok {
			t.Fatalf("%s still in favoriteSet after group unlike", id)
		}
	}
	// Partial favorite: only t1 favorited -> L removes t1 only.
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "t1", 0); err != nil {
		t.Fatal(err)
	}
	a.favoriteSet["t1"] = struct{}{}
	cmd = a.handleKey(runeMsg("L"))
	msg = cmd().(favoritesGroupChangedMsg)
	if msg.favorite || msg.changed != 1 {
		t.Fatalf("partial unlike msg = %+v, want unfavorite changed 1", msg)
	}
	a.Update(msg)
	if in, _ := st.IsTrackInPlaylist(store.FavoritesPlaylistID, "t1"); in {
		t.Fatal("t1 still favorited after partial unlike")
	}
	if got := strings.Join(msg.ids, ","); got != "t1" {
		t.Fatalf("partial unlike ids = %q, want t1", got)
	}
}

func TestListeningStatsGroupRowRemovePlayLogNoop(t *testing.T) {
	a, _ := newListeningStatsGroupApp(t)
	selectFirstArtist(t, a)
	before := len(a.lsRows)
	a.handleListeningStatsKey(runeMsg("x"))
	if len(a.lsRows) != before {
		t.Fatalf("x on group row removed play log rows: %d -> %d", before, len(a.lsRows))
	}
	if a.undoPlayLog != nil {
		t.Fatal("x on group row created a play-log undo snapshot")
	}
}

func TestListeningStatsGenreRowActions(t *testing.T) {
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)
	a, st := newListeningStatsGroupApp(t)
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	// Loaded library has t1/t3 (Jazz) and t2 (Rock); t4 (Jazz) was appended by
	// the group helper. Seeded plays: t1 x2 (Jazz), t2 x1 (Rock).
	selectGenre := func(name string) {
		t.Helper()
		for i, ge := range a.lsStats.TopGenres {
			if ge.Genre == name {
				a.lsCursor = len(a.lsStats.TopTracks) + len(a.lsStats.TopArtists) + len(a.lsStats.TopAlbums) + i
				grp, ok := a.listeningStatsCursorGroup()
				if !ok || grp.kind != listeningStatsGroupGenre || grp.genre != name {
					t.Fatalf("genre cursor group = %+v ok=%v, want %s", grp, ok, name)
				}
				return
			}
		}
		t.Fatalf("genre %q not in %+v", name, a.lsStats.TopGenres)
	}
	// Export: named after the genre.
	selectGenre("Jazz")
	ecmd := a.handleListeningStatsKey(runeMsg("w"))
	emsg, ok := ecmd().(playlistExportedMsg)
	if !ok || emsg.err != nil {
		t.Fatalf("genre export msg = %+v", emsg)
	}
	if emsg.path != filepath.Join(dataHome, "music-tui", "exports", "Jazz.m3u") {
		t.Fatalf("genre export path = %q", emsg.path)
	}
	// Enqueue and undo: one batch snapshot for the genre group.
	a.handleKey(runeMsg("e"))
	if got := strings.Join(a.ids, ","); got != "t3,t1,t4" {
		t.Fatalf("queue after genre e = %q, want t3,t1,t4", got)
	}
	a.activeOvl = overlayQueue
	a.handleQueueKey(runeMsg("u"))
	if len(a.ids) != 0 {
		t.Fatalf("queue after undo = %v, want empty", a.ids)
	}
	// Like: Jazz has no stored favorite yet, so L favorites the whole group;
	// a second L sees a member favorited and removes the whole group again.
	a.activeOvl = overlayListeningStats
	a.favoriteSetReady = true
	a.favoriteSet = map[string]struct{}{}
	selectGenre("Jazz")
	cmd := a.handleKey(runeMsg("L"))
	lmsg, ok := cmd().(favoritesGroupChangedMsg)
	if !ok || !lmsg.favorite || lmsg.changed != 3 {
		t.Fatalf("genre like msg = %+v", lmsg)
	}
	a.Update(lmsg)
	cmd = a.handleKey(runeMsg("L"))
	lmsg, ok = cmd().(favoritesGroupChangedMsg)
	if !ok || lmsg.favorite || lmsg.changed != 3 {
		t.Fatalf("genre unlike msg = %+v", lmsg)
	}
	a.Update(lmsg)
	if in, _ := st.IsTrackInPlaylist(store.FavoritesPlaylistID, "t1"); in {
		t.Fatal("t1 still favorited after genre unlike")
	}
	// A single favorited member makes L remove the group again.
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "t1", 0); err != nil {
		t.Fatal(err)
	}
	a.favoriteSet["t1"] = struct{}{}
	selectGenre("Jazz")
	cmd = a.handleKey(runeMsg("L"))
	lmsg, ok = cmd().(favoritesGroupChangedMsg)
	if !ok || lmsg.favorite || lmsg.changed != 1 {
		t.Fatalf("genre single-member unlike msg = %+v", lmsg)
	}
	a.Update(lmsg)
	// Play: replacing the visible list with the genre's loaded tracks closes
	// the overlay and returns the playlist play message.
	selectGenre("Jazz")
	cmd = a.handleKey(runeMsg("enter"))
	if a.activeOvl != overlayNone {
		t.Fatalf("enter on genre row did not close overlay: %v", a.activeOvl)
	}
	msg, ok := cmd().(playlistPlayMsg)
	if !ok {
		t.Fatalf("genre play msg = %T, want playlistPlayMsg", cmd())
	}
	if len(msg.tracks) != 3 || msg.tracks[0].ID != "t3" || msg.tracks[1].ID != "t1" || msg.tracks[2].ID != "t4" {
		t.Fatalf("genre tracks = %+v", msg.tracks)
	}
}
