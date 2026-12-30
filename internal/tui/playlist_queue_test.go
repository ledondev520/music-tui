package tui

import (
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func playlistQueueTestApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	st := openActionTestStore(t)
	for _, id := range []string{"t1", "t2", "t3", "t4"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/m/" + id + ".mp3", Title: "Song " + id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	mix, err := st.CreatePlaylist("Mix")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"t2", "t3", "t1"} {
		if err := st.AddTrackToPlaylist(mix.ID, id, 0); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := st.CreatePlaylist("Empty"); err != nil {
		t.Fatal(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	a := testApp()
	a.st = st
	a.W, a.H = 120, 30
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.Update(a.cmdLoadPlaylists()())
	return a, st
}

func findPlaylist(t *testing.T, a *App, name string) int {
	t.Helper()
	for i, pl := range a.playlists {
		if pl.Name == name {
			return i
		}
	}
	t.Fatalf("playlist %q not found in %v", name, a.playlists)
	return -1
}

func TestPlaylistListAppendQueuesTracksAndSkipsExisting(t *testing.T) {
	a, _ := playlistQueueTestApp(t)
	a.listCursor = findPlaylist(t, a, "Mix")
	a.ids = []string{"t4", "t2"}
	cmd := a.handlePlaylistListKey(runeMsg("I"))
	if cmd == nil {
		t.Fatal("I in playlist list returned nil command")
	}
	msg := cmd().(playlistQueuedMsg)
	if msg.err != nil {
		t.Fatalf("queue playlist err = %v", msg.err)
	}
	a.Update(msg)
	// Mix order is t2, t3, t1; t2 is already queued so only t3, t1 append.
	want := []string{"t4", "t2", "t3", "t1"}
	if strings.Join(a.ids, ",") != strings.Join(want, ",") {
		t.Fatalf("queue after append = %v, want %v", a.ids, want)
	}
	if !strings.Contains(a.statusMsg, "2") || !strings.Contains(a.statusMsg, "Mix") {
		t.Fatalf("status = %q, want count and playlist name", a.statusMsg)
	}
	if a.statusMsgExpiry.IsZero() {
		t.Fatal("status expiry not set")
	}
}

func TestPlaylistListPlayNextPrependsInOrder(t *testing.T) {
	a, _ := playlistQueueTestApp(t)
	a.listCursor = findPlaylist(t, a, "Mix")
	a.ids = []string{"t4"}
	cmd := a.handlePlaylistListKey(runeMsg("H"))
	if cmd == nil {
		t.Fatal("H in playlist list returned nil command")
	}
	a.Update(cmd().(playlistQueuedMsg))
	want := []string{"t2", "t3", "t1", "t4"}
	if strings.Join(a.ids, ",") != strings.Join(want, ",") {
		t.Fatalf("queue after play-next = %v, want %v", a.ids, want)
	}
}

func TestPlaylistListQueueEmptyAndAllQueued(t *testing.T) {
	a, _ := playlistQueueTestApp(t)
	a.listCursor = findPlaylist(t, a, "Empty")
	a.ids = nil
	a.Update(a.handlePlaylistListKey(runeMsg("I"))().(playlistQueuedMsg))
	if len(a.ids) != 0 {
		t.Fatalf("empty playlist changed queue: %v", a.ids)
	}
	if a.statusMsg != T("playlist_queue_empty") {
		t.Fatalf("status = %q, want empty playlist notice", a.statusMsg)
	}

	a.listCursor = findPlaylist(t, a, "Mix")
	a.ids = []string{"t2", "t3", "t1"}
	a.Update(a.handlePlaylistListKey(runeMsg("I"))().(playlistQueuedMsg))
	if strings.Join(a.ids, ",") != "t2,t3,t1" {
		t.Fatalf("all-queued changed queue: %v", a.ids)
	}
	if a.statusMsg != "All 3 tracks already queued" {
		t.Fatalf("status = %q, want all queued notice", a.statusMsg)
	}
}

func TestPlaylistListQueueUnderFilterUsesRealPlaylist(t *testing.T) {
	a, _ := playlistQueueTestApp(t)
	a.searchInput.SetValue("mix")
	a.applyPlaylistListFilter()
	if a.playlistListViewLen() != 1 {
		t.Fatalf("filtered view = %d, want 1", a.playlistListViewLen())
	}
	cmd := a.handlePlaylistListKey(runeMsg("I"))
	if cmd == nil {
		t.Fatal("I under filter returned nil")
	}
	a.Update(cmd().(playlistQueuedMsg))
	if strings.Join(a.ids, ",") != "t2,t3,t1" {
		t.Fatalf("queue = %v, want Mix order", a.ids)
	}
}

func TestPlaylistListQueueSkipsMissingTracks(t *testing.T) {
	a, st := playlistQueueTestApp(t)
	a.listCursor = findPlaylist(t, a, "Mix")
	// Prune t3 from the library; the playlist still references it.
	existing := map[string]struct{}{
		"/m/t1.mp3": {}, "/m/t2.mp3": {}, "/m/t4.mp3": {},
	}
	if _, err := st.PruneMissing(existing); err != nil {
		t.Fatalf("PruneMissing: %v", err)
	}
	cmd := a.handlePlaylistListKey(runeMsg("I"))
	if cmd == nil {
		t.Fatal("I returned nil")
	}
	msg := cmd().(playlistQueuedMsg)
	if strings.Join(msg.ids, ",") != "t2,t1" {
		t.Fatalf("ids = %v, want only valid tracks t2,t1", msg.ids)
	}
	a.Update(msg)
	if strings.Join(a.ids, ",") != "t2,t1" {
		t.Fatalf("queue = %v, want t2,t1", a.ids)
	}
}

func TestPlaylistListQueueKeymapAndREADME(t *testing.T) {
	a := testApp()
	for key, want := range map[string]ActionID{"I": actionQueuePlaylistAppend, "H": actionQueuePlaylistNext} {
		if got, ok := registry.Resolve([]Scope{scopePlaylistList, scopeGlobal}, runeMsg(key), a); !ok || got != want {
			t.Fatalf("%s in playlist list resolved to %q ok=%v, want %s", key, got, ok, want)
		}
	}
	if got, ok := registry.Resolve([]Scope{scopeLocalTracks, scopeTracklist, scopeGlobal}, runeMsg("I"), a); ok && got == actionQueuePlaylistAppend {
		t.Fatal("I resolved to playlist append outside playlist list")
	}
	if got, ok := registry.Resolve([]Scope{scopePlaylistTracks, scopeTracklist, scopeGlobal}, runeMsg("H"), a); ok && got == actionQueuePlaylistNext {
		t.Fatal("H resolved to playlist next outside playlist list")
	}
	table := ReadmeKeyTables()
	for _, want := range []string{"Append playlist to queue", "Play playlist next"} {
		if !strings.Contains(table, want) {
			t.Fatalf("README key table missing %q", want)
		}
	}
}

func TestPlaylistListQueueFavoritesAndStatusTransient(t *testing.T) {
	a, st := playlistQueueTestApp(t)
	// Favorites playlist includes t1.
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "t1", 0); err != nil {
		t.Fatal(err)
	}
	a.Update(a.cmdLoadPlaylists()())
	a.listCursor = findPlaylist(t, a, T("playlist_favorites_name"))
	cmd := a.handlePlaylistListKey(runeMsg("I"))
	if cmd == nil {
		t.Fatal("I on favorites returned nil")
	}
	a.Update(cmd().(playlistQueuedMsg))
	if strings.Join(a.ids, ",") != "t1" {
		t.Fatalf("queue = %v, want t1 from favorites", a.ids)
	}
	// Queue adds no duplicates on a second press and reports all queued.
	a.Update(a.handlePlaylistListKey(runeMsg("I"))().(playlistQueuedMsg))
	if strings.Join(a.ids, ",") != "t1" {
		t.Fatalf("queue after repeat = %v, want t1", a.ids)
	}
	if a.statusMsg != "All 1 tracks already queued" {
		t.Fatalf("status = %q", a.statusMsg)
	}
}
