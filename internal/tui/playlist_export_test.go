package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func exportTestApp(t *testing.T, dataHome string) (*App, *store.Store) {
	t.Helper()
	t.Setenv("XDG_DATA_HOME", dataHome)
	st := openActionTestStore(t)
	for _, id := range []string{"t1", "t2", "t3"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/m/" + id + ".mp3", Title: "Song " + id, Artist: "Art"}, 1); err != nil {
			t.Fatal(err)
		}
	}
	src, err := st.CreatePlaylist("Road / Trip")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"t2", "t1"} {
		if err := st.AddTrackToPlaylist(src.ID, id, 0); err != nil {
			t.Fatal(err)
		}
	}
	a := testApp()
	a.st = st
	a.W, a.H = 120, 30
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.Update(a.cmdLoadPlaylists()())
	a.listCursor = 1
	if a.currentPlaylist().Name != "Road / Trip" {
		t.Fatalf("setup cursor on %q", a.currentPlaylist().Name)
	}
	return a, st
}

func TestPlaylistExportKeyWritesM3UAndStatus(t *testing.T) {
	dataHome := t.TempDir()
	a, _ := exportTestApp(t, dataHome)
	cmd := a.handlePlaylistListKey(runeMsg("w"))
	if cmd == nil {
		t.Fatal("w in playlist list returned nil command")
	}
	msg := cmd().(playlistExportedMsg)
	if msg.err != nil {
		t.Fatalf("export err = %v", msg.err)
	}
	wantPath := filepath.Join(dataHome, "music-tui", "exports", "Road _ Trip.m3u")
	if msg.path != wantPath {
		t.Fatalf("export path = %q, want %q", msg.path, wantPath)
	}
	a.Update(msg)
	if !strings.Contains(a.statusMsg, wantPath) {
		t.Fatalf("status = %q, want exported path", a.statusMsg)
	}
	data, err := os.ReadFile(wantPath)
	if err != nil {
		t.Fatal(err)
	}
	want := "#EXTM3U\n#EXTINF:0,Art - Song t2\n/m/t2.mp3\n#EXTINF:0,Art - Song t1\n/m/t1.mp3\n"
	if string(data) != want {
		t.Fatalf("m3u =\n%q\nwant\n%q", string(data), want)
	}
}

func TestPlaylistExportEmptyAndFavorites(t *testing.T) {
	dataHome := t.TempDir()
	a, _ := exportTestApp(t, dataHome)
	// Favorites is empty: export only writes the header.
	a.listCursor = 0
	msg := a.handlePlaylistListKey(runeMsg("w"))().(playlistExportedMsg)
	if msg.err != nil {
		t.Fatalf("favorites export err = %v", msg.err)
	}
	base := filepath.Base(msg.path)
	if base == "" || !strings.HasSuffix(base, ".m3u") {
		t.Fatalf("export path = %q", msg.path)
	}
	data, _ := os.ReadFile(msg.path)
	if string(data) != "#EXTM3U\n" {
		t.Fatalf("empty playlist m3u = %q", string(data))
	}
}

func TestPlaylistExportUnderFilterUsesRealPlaylist(t *testing.T) {
	dataHome := t.TempDir()
	a, _ := exportTestApp(t, dataHome)
	a.listCursor = 1 // Road / Trip
	a.handlePlaylistListKey(runeMsg("/"))
	for _, ch := range "road" {
		a.handleSearchKey(runeMsg(string(ch)))
	}
	if a.playlistListViewLen() != 1 || a.currentPlaylist().Name != "Road / Trip" {
		t.Fatalf("filter view=%d cursor=%q", a.playlistListViewLen(), a.currentPlaylist().Name)
	}
	msg := a.handlePlaylistListKey(runeMsg("w"))().(playlistExportedMsg)
	if msg.err != nil {
		t.Fatalf("filtered export err = %v", msg.err)
	}
	data, err := os.ReadFile(msg.path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "/m/t2.mp3") {
		t.Fatalf("filtered export content = %q", string(data))
	}
}

func TestPlaylistExportErrorStatus(t *testing.T) {
	a := testApp()
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.playlists = []store.Playlist{{ID: "p1", Name: "Road"}}
	a.listCursor = 0
	msg := a.handlePlaylistListKey(runeMsg("w"))().(playlistExportedMsg)
	if msg.err == nil {
		t.Fatal("nil store export should error")
	}
	a.Update(msg)
	if !strings.Contains(a.statusMsg, "Export failed") {
		t.Fatalf("status = %q, want export failed", a.statusMsg)
	}
}

func TestPlaylistExportKeymapHelpAndReadme(t *testing.T) {
	a, _ := exportTestApp(t, t.TempDir())
	scopes := a.activeScopes()
	if got, ok := registry.Resolve(scopes, runeMsg("w"), a); !ok || got != actionPlaylistExport {
		t.Fatalf("w in playlist list resolved to %q, want %s", got, actionPlaylistExport)
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Export playlist to M3U") {
		t.Fatal("README key table missing Export playlist to M3U")
	}
	// Local track list keeps queue.insert_next on E.
	b := testApp()
	b.activeTab = tabLocal
	if got, ok := registry.Resolve(b.activeScopes(), runeMsg("E"), b); !ok || got != actionQueueInsert {
		t.Fatalf("E in local tracks resolved to %q, want %s", got, actionQueueInsert)
	}
	if got, ok := registry.Resolve(b.activeScopes(), runeMsg("w"), b); !ok || got != actionExportM3U {
		t.Fatalf("w in local tracks resolved to %q (ok=%v), want %s", got, ok, actionExportM3U)
	}
}
