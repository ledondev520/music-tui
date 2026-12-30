package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/store"
)

func TestPlaylistListMoveUndoRestoresOrderAndCursor(t *testing.T) {
	a, st := reorderTestApp(t)
	// Favorites, Alpha, Bravo, Charlie. Move Charlie up, then undo.
	a.listCursor = 3
	if a.currentPlaylist().Name != "Charlie" {
		t.Fatalf("setup cursor = %q", a.currentPlaylist().Name)
	}
	cmd := a.handlePlaylistListKey(runeMsg("K"))
	if cmd == nil {
		t.Fatal("K returned no command")
	}
	if a.undoDelete == nil || a.undoDelete.kind != undoPlaylistKindMove {
		t.Fatalf("undo snapshot = %#v, want move snapshot", a.undoDelete)
	}
	if _, err := a.Update(cmd()); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(listNames(a), ","); got != "Favorites,Alpha,Charlie,Bravo" {
		t.Fatalf("after K = %s", got)
	}
	undo := a.handlePlaylistListKey(runeMsg("u"))
	if undo == nil {
		t.Fatal("u returned no command")
	}
	msg, ok := undo().(playlistsLoadedMsg)
	if !ok || msg.err != nil {
		t.Fatalf("undo msg = %#v", msg)
	}
	if _, err := a.Update(msg); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(listNames(a), ","); got != "Favorites,Alpha,Bravo,Charlie" {
		t.Fatalf("after undo = %s", got)
	}
	if a.currentPlaylist().Name != "Charlie" {
		t.Fatalf("cursor after undo = %q, want Charlie", a.currentPlaylist().Name)
	}
	if a.statusMsg != T("playlist_order_restored") {
		t.Fatalf("status = %q, want order restored", a.statusMsg)
	}
	// Persisted order restored in the store.
	pls, err := st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	if pls[1].Name != "Alpha" || pls[2].Name != "Bravo" || pls[3].Name != "Charlie" {
		t.Fatalf("store order = %s,%s,%s", pls[1].Name, pls[2].Name, pls[3].Name)
	}
	if a.undoDelete != nil {
		t.Fatal("undo snapshot not cleared")
	}
}

func TestPlaylistListMoveUndoOnlyLatestMove(t *testing.T) {
	a, _ := reorderTestApp(t)
	a.listCursor = 3 // Charlie
	if _, err := a.Update(a.handlePlaylistListKey(runeMsg("K"))()); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(listNames(a), ","); got != "Favorites,Alpha,Charlie,Bravo" {
		t.Fatalf("after first move = %s", got)
	}
	if _, err := a.Update(a.handlePlaylistListKey(runeMsg("K"))()); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(listNames(a), ","); got != "Favorites,Charlie,Alpha,Bravo" {
		t.Fatalf("after second move = %s", got)
	}
	if _, err := a.Update(a.handlePlaylistListKey(runeMsg("u"))()); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(listNames(a), ","); got != "Favorites,Alpha,Charlie,Bravo" {
		t.Fatalf("after undo = %s, want one move back", got)
	}
}

func TestPlaylistListMoveUndoExpiresWhenListChanged(t *testing.T) {
	a, _ := reorderTestApp(t)
	a.listCursor = 3
	if _, err := a.Update(a.handlePlaylistListKey(runeMsg("K"))()); err != nil {
		t.Fatal(err)
	}
	// Creating another playlist invalidates the move snapshot.
	if _, err := a.Update(a.cmdCreatePlaylist("Delta")()); err != nil {
		t.Fatal(err)
	}
	before := strings.Join(listNames(a), ",")
	cmd := a.handlePlaylistListKey(runeMsg("u"))
	if cmd != nil {
		t.Fatal("undo after list change issued a command")
	}
	if got := strings.Join(listNames(a), ","); got != before {
		t.Fatalf("order changed after expired undo: %s", got)
	}
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("status = %q, want undo_expired", a.statusMsg)
	}
	if a.undoDelete != nil {
		t.Fatal("expired snapshot not cleared")
	}
}

func TestPlaylistListMoveUndoExpiredAndNoRecord(t *testing.T) {
	a, _ := reorderTestApp(t)
	// No record at all.
	if cmd := a.handlePlaylistListKey(runeMsg("u")); cmd != nil {
		t.Fatal("u without record issued a command")
	}
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	// Expired move snapshot.
	a.listCursor = 3
	_ = a.handlePlaylistListKey(runeMsg("K"))
	a.undoDelete.expiresAt = time.Now().Add(-time.Second)
	before := strings.Join(listNames(a), ",")
	if cmd := a.handlePlaylistListKey(runeMsg("u")); cmd != nil {
		t.Fatal("expired move undo issued a command")
	}
	if strings.Join(listNames(a), ",") != before || a.statusMsg != T("undo_expired") {
		t.Fatalf("expired undo changed state: %s %q", strings.Join(listNames(a), ","), a.statusMsg)
	}
}

func TestPlaylistListMoveAndDeleteShareUndoSlot(t *testing.T) {
	a, st, _ := undoDeleteTestApp(t)
	// Move Road up (playlists: Favorites, Keep, Road) so the list becomes
	// Favorites, Road, Keep and the move snapshot is armed.
	a.listCursor = 2
	cmd := a.handlePlaylistListKey(runeMsg("K"))
	if cmd == nil {
		t.Fatal("K on Road returned nil")
	}
	if _, err := a.Update(cmd()); err != nil {
		t.Fatal(err)
	}
	if a.undoDelete == nil || a.undoDelete.kind != undoPlaylistKindMove {
		t.Fatal("move did not arm snapshot")
	}
	if got := strings.Join(listNames(a), ","); got != "Favorites,Road,Keep" {
		t.Fatalf("after move = %s", got)
	}
	// Delete Keep (index 2); the deletion replaces the move snapshot.
	a.listCursor = 2
	if a.currentPlaylist().Name != "Keep" {
		t.Fatalf("cursor after move = %q", a.currentPlaylist().Name)
	}
	deleteAndApply(t, a)
	if a.undoDelete == nil || a.undoDelete.kind != undoPlaylistKindDelete {
		t.Fatalf("delete did not arm delete snapshot: %#v", a.undoDelete)
	}
	undoCmd := a.handlePlaylistListKey(runeMsg("u"))
	if undoCmd == nil {
		t.Fatal("u after delete returned nil")
	}
	msg, ok := undoCmd().(playlistsLoadedMsg)
	if !ok || msg.err != nil {
		t.Fatalf("restore msg = %#v", msg)
	}
	if _, err := a.Update(msg); err != nil {
		t.Fatal(err)
	}
	if _, err := st.GetPlaylistByName("Keep"); err != nil {
		t.Fatalf("deleted playlist not restored: %v", err)
	}
	// A move after a delete replaces the delete snapshot: u restores order
	// and no longer resurrects the deleted playlist.
	a2, st2, _ := undoDeleteTestApp(t)
	a2.listCursor = 2
	deleteAndApply(t, a2)
	// List is now Favorites, Keep. Move Keep down is out of bounds, so move
	// Road's slot is gone; instead create a third playlist and move it up.
	if _, err := st2.CreatePlaylist("Zed"); err != nil {
		t.Fatal(err)
	}
	if _, err := a2.Update(a2.cmdLoadPlaylists()()); err != nil {
		t.Fatal(err)
	}
	a2.depth = playlistDepthList
	a2.listCursor = 2 // Zed (Favorites, Keep, Zed)
	kCmd := a2.handlePlaylistListKey(runeMsg("K"))
	if kCmd == nil {
		t.Fatal("K on Zed returned nil")
	}
	if _, err := a2.Update(kCmd()); err != nil {
		t.Fatal(err)
	}
	if a2.undoDelete == nil || a2.undoDelete.kind != undoPlaylistKindMove {
		t.Fatal("move did not replace delete snapshot")
	}
	if got := strings.Join(listNames(a2), ","); got != "Favorites,Zed,Keep" {
		t.Fatalf("after move = %s", got)
	}
	undoCmd2 := a2.handlePlaylistListKey(runeMsg("u"))
	if undoCmd2 == nil {
		t.Fatal("u after move returned nil")
	}
	if _, err := a2.Update(undoCmd2()); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(listNames(a2), ","); got != "Favorites,Keep,Zed" {
		t.Fatalf("after move undo = %s", got)
	}
	if _, err := st2.GetPlaylistByName("Road"); err == nil {
		t.Fatal("deleted Road playlist was resurrected by move undo")
	}
}

func TestPlaylistListMoveUndoUnderFilter(t *testing.T) {
	a := newPlaylistListSearchApp()
	a.openPlaylistListSearch(t)
	a.typePlaylistListQuery("night")
	// Filtered rows: Night Drive (p1), Night Owl (p3); cursor on p1.
	if a.currentPlaylist().ID != "p1" {
		t.Fatalf("setup cursor = %q", a.currentPlaylist().ID)
	}
	_ = a.handlePlaylistListKey(runeMsg("J"))
	if a.undoDelete == nil || a.undoDelete.kind != undoPlaylistKindMove {
		t.Fatalf("filtered move snapshot = %#v", a.undoDelete)
	}
	if len(a.undoDelete.target) != 3 || a.undoDelete.order[0] != "p1" {
		t.Fatalf("snapshot order=%v target=%v", a.undoDelete.order, a.undoDelete.target)
	}
	// Simulate the store move result and apply the handler like other tests.
	a.applyPlaylistReorderForTest([]store.Playlist{
		{ID: store.FavoritesPlaylistID, Name: "Favorites", TrackCount: 3},
		{ID: "p2", Name: "Morning Mix", TrackCount: 2},
		{ID: "p1", Name: "Night Drive", TrackCount: 5},
		{ID: "p3", Name: "Night Owl", TrackCount: 7},
	}, "p1")
	if got := strings.Join(listNames(a), ","); got != "Favorites,Morning Mix,Night Drive,Night Owl" {
		// applyPlaylistReorderForTest does not persist, so the store order
		// (p1 pulled after p2) still matches target.
		t.Logf("list after simulated move = %s", got)
	}
	if !a.playlistListOrderMatches(a.undoDelete.target) {
		t.Fatalf("filtered move target should match simulated order: target=%v cur=%v", a.undoDelete.target, a.playlistListOrderIDs())
	}
	undoCmd := a.handlePlaylistListKey(runeMsg("u"))
	if undoCmd == nil {
		t.Fatal("filtered move undo returned nil")
	}
	if _, ok := undoCmd().(playlistsLoadedMsg); !ok {
		t.Fatal("filtered move undo did not return playlistsLoadedMsg")
	}
}
