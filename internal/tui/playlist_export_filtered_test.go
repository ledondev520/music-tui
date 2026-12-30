package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func TestPlaylistExportFilteredWritesEachMatch(t *testing.T) {
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)
	st := openActionTestStore(t)
	for _, id := range []string{"t1", "t2", "t3"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/m/" + id + ".mp3", Title: "Song " + id, Artist: "Art"}, 1); err != nil {
			t.Fatal(err)
		}
	}
	p1, err := st.CreatePlaylist("Night Drive")
	if err != nil {
		t.Fatal(err)
	}
	p2, err := st.CreatePlaylist("Night Owl")
	if err != nil {
		t.Fatal(err)
	}
	p3, err := st.CreatePlaylist("Morning Mix")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(p1.ID, "t2", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(p2.ID, "t1", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(p3.ID, "t3", 0); err != nil {
		t.Fatal(err)
	}
	a := testApp()
	a.st = st
	a.W, a.H = 120, 30
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.Update(a.cmdLoadPlaylists()())
	a.searchInput.SetValue("night")
	a.applyPlaylistListFilter()
	if a.playlistListViewLen() != 2 {
		t.Fatalf("filtered playlists = %d, want 2", a.playlistListViewLen())
	}
	cmd := a.handlePlaylistListKey(runeMsg("W"))
	if cmd == nil {
		t.Fatal("W in playlist list returned nil command")
	}
	msg := cmd().(playlistBatchExportedMsg)
	if msg.err != nil {
		t.Fatalf("batch export err = %v", msg.err)
	}
	if msg.count != 2 {
		t.Fatalf("exported count = %d, want 2", msg.count)
	}
	dir := filepath.Join(dataHome, "music-tui", "exports")
	for _, name := range []string{"Night Drive.m3u", "Night Owl.m3u"} {
		path := filepath.Join(dir, name)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("missing exported file %s: %v", path, err)
		}
		if !strings.Contains(string(data), "#EXTM3U") {
			t.Fatalf("%s missing #EXTM3U header: %q", path, data)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "Morning Mix.m3u")); !os.IsNotExist(err) {
		t.Fatal("non-matching playlist was exported")
	}
	a.Update(msg)
	if !strings.Contains(a.statusMsg, "2") || !strings.Contains(a.statusMsg, dir) {
		t.Fatalf("status = %q, want count and dir", a.statusMsg)
	}
	if a.plListQuery != "night" || a.playlistListViewLen() != 2 {
		t.Fatalf("filter changed after export: %q len=%d", a.plListQuery, a.playlistListViewLen())
	}
}

func TestPlaylistExportFilteredWithoutFilterExportsSelected(t *testing.T) {
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)
	st := openActionTestStore(t)
	for _, id := range []string{"t1", "t2"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/m/" + id + ".mp3", Title: "Song " + id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	p1, err := st.CreatePlaylist("Alpha")
	if err != nil {
		t.Fatal(err)
	}
	p2, err := st.CreatePlaylist("Beta")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(p1.ID, "t1", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(p2.ID, "t2", 0); err != nil {
		t.Fatal(err)
	}
	a := testApp()
	a.st = st
	a.W, a.H = 120, 30
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.Update(a.cmdLoadPlaylists()())
	for i, pl := range a.playlists {
		if pl.ID == p1.ID {
			a.listCursor = i
		}
	}
	cmd := a.handlePlaylistListKey(runeMsg("W"))
	if cmd == nil {
		t.Fatal("W returned nil")
	}
	msg := cmd().(playlistExportedMsg)
	if msg.err != nil {
		t.Fatalf("export err = %v", msg.err)
	}
	if !strings.HasSuffix(msg.path, "Alpha.m3u") {
		t.Fatalf("export path = %q, want Alpha.m3u", msg.path)
	}
	if _, err := os.Stat(filepath.Join(dataHome, "music-tui", "exports", "Beta.m3u")); !os.IsNotExist(err) {
		t.Fatal("Beta was exported even though cursor selected Alpha")
	}
}

func TestPlaylistExportFilteredUniqueNames(t *testing.T) {
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)
	st := openActionTestStore(t)
	for _, id := range []string{"t1", "t2"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/m/" + id + ".mp3", Title: "Song " + id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	// Two playlists whose sanitised names collide ("A/B" and "A_B").
	p1, err := st.CreatePlaylist("A/B")
	if err != nil {
		t.Fatal(err)
	}
	p2, err := st.CreatePlaylist("A_B")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(p1.ID, "t1", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(p2.ID, "t2", 0); err != nil {
		t.Fatal(err)
	}
	a := testApp()
	a.st = st
	a.W, a.H = 120, 30
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.Update(a.cmdLoadPlaylists()())
	a.searchInput.SetValue("a")
	a.applyPlaylistListFilter()
	// The filter "a" matches both colliding playlists, so W exports both;
	// the second file must get the -2 suffix instead of overwriting the first.
	dir := filepath.Join(dataHome, "music-tui", "exports")
	batch := a.cmdExportFilteredPlaylists([]store.Playlist{
		{ID: p1.ID, Name: "A/B"},
		{ID: p2.ID, Name: "A_B"},
	})
	bmsg := batch().(playlistBatchExportedMsg)
	if bmsg.err != nil || bmsg.count != 2 {
		t.Fatalf("batch msg = %+v", bmsg)
	}
	if _, err := os.Stat(filepath.Join(dir, "A_B.m3u")); err != nil {
		t.Fatalf("first colliding file missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "A_B-2.m3u")); err != nil {
		t.Fatalf("second colliding file missing (want -2 suffix): %v", err)
	}
}

func TestPlaylistExportFilteredNoMatch(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	st := openActionTestStore(t)
	if _, err := st.CreatePlaylist("Alpha"); err != nil {
		t.Fatal(err)
	}
	a := testApp()
	a.st = st
	a.W, a.H = 120, 30
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.Update(a.cmdLoadPlaylists()())
	a.searchInput.SetValue("zzz")
	a.applyPlaylistListFilter()
	if a.playlistListViewLen() != 0 {
		t.Fatalf("filtered len = %d, want 0", a.playlistListViewLen())
	}
	cmd := a.handlePlaylistListKey(runeMsg("W"))
	if cmd == nil {
		t.Fatal("W returned nil on empty filter")
	}
	a.Update(cmd())
	if a.statusMsg != T("playlist_export_none") {
		t.Fatalf("status = %q, want no playlists notice", a.statusMsg)
	}
}

func TestPlaylistExportFilteredKeymapAndREADME(t *testing.T) {
	a := testApp()
	if got, ok := registry.Resolve([]Scope{scopePlaylistList, scopeGlobal}, runeMsg("W"), a); !ok || got != actionPlaylistExportFiltered {
		t.Fatalf("W in playlist list resolved to %q ok=%v, want %s", got, ok, actionPlaylistExportFiltered)
	}
	if got, ok := registry.Resolve([]Scope{scopeLocalTracks, scopeTracklist, scopeGlobal}, runeMsg("W"), a); ok && got == actionPlaylistExportFiltered {
		t.Fatal("W resolved to export_filtered outside playlist list")
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Export filtered playlists to M3U") {
		t.Fatal("README key table missing Export filtered playlists to M3U")
	}
}
