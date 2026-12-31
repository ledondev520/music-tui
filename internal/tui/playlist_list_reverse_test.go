package tui

import (
	"strings"
	"testing"
	"time"
)

func TestPlaylistListReverseReversesAndKeepsCursor(t *testing.T) {
	a, st := reorderTestApp(t)
	// Favorites, Alpha, Bravo, Charlie; cursor on Bravo.
	a.listCursor = 2
	if a.currentPlaylist().Name != "Bravo" {
		t.Fatalf("setup cursor = %q", a.currentPlaylist().Name)
	}
	cmd := a.handlePlaylistListKey(runeMsg("V"))
	if cmd == nil {
		t.Fatal("V returned no command")
	}
	if a.undoDelete == nil || a.undoDelete.kind != undoPlaylistKindMove {
		t.Fatalf("undo snapshot = %#v, want move snapshot", a.undoDelete)
	}
	if got := strings.Join(listNames(a), ","); got != "Favorites,Charlie,Bravo,Alpha" {
		t.Fatalf("local order after V = %s", got)
	}
	if a.currentPlaylist().Name != "Bravo" {
		t.Fatalf("cursor after V = %q, want Bravo", a.currentPlaylist().Name)
	}
	if a.statusMsg != "Reversed 3 playlists" && a.statusMsg != "已反转 3 个歌单" {
		t.Fatalf("status = %q", a.statusMsg)
	}
	msg, ok := cmd().(playlistsLoadedMsg)
	if !ok || msg.err != nil {
		t.Fatalf("reverse msg = %#v", msg)
	}
	if _, err := a.Update(msg); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(listNames(a), ","); got != "Favorites,Charlie,Bravo,Alpha" {
		t.Fatalf("after persist = %s", got)
	}
	if a.currentPlaylist().Name != "Bravo" {
		t.Fatalf("cursor after persist = %q, want Bravo", a.currentPlaylist().Name)
	}
	pls, _ := st.GetPlaylists()
	if pls[1].Name != "Charlie" || pls[2].Name != "Bravo" || pls[3].Name != "Alpha" {
		t.Fatalf("store order = %s,%s,%s", pls[1].Name, pls[2].Name, pls[3].Name)
	}
}

func TestPlaylistListReverseUndoRestoresOrderAndCursor(t *testing.T) {
	a, st := reorderTestApp(t)
	a.listCursor = 2 // Bravo
	cmd := a.handlePlaylistListKey(runeMsg("V"))
	if cmd == nil {
		t.Fatal("V returned no command")
	}
	a.Update(cmd())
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
	if a.currentPlaylist().Name != "Bravo" {
		t.Fatalf("cursor after undo = %q, want Bravo", a.currentPlaylist().Name)
	}
	if a.statusMsg != T("playlist_order_restored") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	pls, _ := st.GetPlaylists()
	if pls[1].Name != "Alpha" || pls[2].Name != "Bravo" || pls[3].Name != "Charlie" {
		t.Fatalf("store order = %s,%s,%s", pls[1].Name, pls[2].Name, pls[3].Name)
	}
	if a.undoDelete != nil {
		t.Fatal("undo snapshot not cleared")
	}
}

func TestPlaylistListReverseFavoritesAndNoop(t *testing.T) {
	a, _ := reorderTestApp(t)
	a.listCursor = 0 // Favorites
	cmd := a.handlePlaylistListKey(runeMsg("V"))
	if cmd == nil {
		t.Fatal("V on favorites cursor returned no command")
	}
	if got := strings.Join(listNames(a), ","); got != "Favorites,Charlie,Bravo,Alpha" {
		t.Fatalf("order after V on favorites = %s", got)
	}
	if a.currentPlaylist().Name != "Favorites" {
		t.Fatalf("cursor left favorites: %q", a.currentPlaylist().Name)
	}
	a.Update(cmd())

	// A single non-Favorites playlist: reverse is a silent no-op.
	b, _ := reorderTestApp(t)
	b.playlists = b.playlists[:2] // Favorites, Alpha
	b.undoDelete = nil
	b.statusMsg = ""
	if cmd := b.handlePlaylistListKey(runeMsg("V")); cmd != nil {
		t.Fatal("V with one non-favorites playlist returned a command")
	}
	if got := strings.Join(listNames(b), ","); got != "Favorites,Alpha" {
		t.Fatalf("order changed by noop: %s", got)
	}
	if b.statusMsg != "" || b.undoDelete != nil {
		t.Fatalf("noop changed state: status=%q undo=%+v", b.statusMsg, b.undoDelete)
	}
}

func TestPlaylistListReverseUndoExpires(t *testing.T) {
	a, _ := reorderTestApp(t)
	a.listCursor = 1
	cmd := a.handlePlaylistListKey(runeMsg("V"))
	a.Update(cmd())
	a.undoDelete.expiresAt = time.Now().Add(-time.Second)
	a.statusMsg = ""
	if undo := a.handlePlaylistListKey(runeMsg("u")); undo != nil {
		t.Fatal("expired undo returned a command")
	}
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	if got := strings.Join(listNames(a), ","); got != "Favorites,Charlie,Bravo,Alpha" {
		t.Fatalf("expired undo changed order: %s", got)
	}
}

func TestPlaylistListReverseKeymap(t *testing.T) {
	a, _ := reorderTestApp(t)
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("V"), a); !ok || got != actionPlaylistListReverse {
		t.Fatalf("V in playlist list = %q, want %s", got, actionPlaylistListReverse)
	}
	for _, scopes := range [][]Scope{
		{scopeOverlayQueue, scopeGlobal},
		{scopeOverlayRecent, scopeGlobal},
		{scopeOverlayTopPlayed, scopeGlobal},
	} {
		if got, ok := registry.Resolve(scopes, runeMsg("V"), a); ok && got == actionPlaylistListReverse {
			t.Fatalf("V in %v = %s, must not be playlist.list_reverse", scopes, got)
		}
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Reverse playlist order") {
		t.Fatal("README key table missing playlist.list_reverse")
	}
}
