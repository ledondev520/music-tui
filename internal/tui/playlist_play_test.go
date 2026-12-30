package tui

import (
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func playlistPlayTestApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	st := openActionTestStore(t)
	tracks := make([]library.Track, 0, 3)
	for _, id := range []string{"t1", "t2", "t3"} {
		tr := library.Track{ID: id, Path: "/m/" + id + ".mp3", Title: "Song " + id}
		tracks = append(tracks, tr)
		if err := st.UpsertTrack(tr, 1); err != nil {
			t.Fatal(err)
		}
	}
	mix, err := st.CreatePlaylist("Mix")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"t2", "t3"} {
		if err := st.AddTrackToPlaylist(mix.ID, id, 0); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := st.CreatePlaylist("Empty"); err != nil {
		t.Fatal(err)
	}
	a := testApp(tracks...)
	a.st = st
	a.W, a.H = 120, 30
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.Update(a.cmdLoadPlaylists()())
	return a, st
}

func playlistPlayCursor(t *testing.T, a *App, name string) int {
	t.Helper()
	for i, pl := range a.playlists {
		if pl.Name == name {
			return i
		}
	}
	t.Fatalf("playlist %q not found", name)
	return -1
}

func TestPlaylistListPlayFromTopReplacesVisibleList(t *testing.T) {
	a, _ := playlistPlayTestApp(t)
	a.listCursor = playlistPlayCursor(t, a, "Mix")
	cmd := a.handlePlaylistListKey(runeMsg("P"))
	if cmd == nil {
		t.Fatal("P in playlist list returned nil command")
	}
	a.Update(cmd())
	// The playlist order is now the playback list, cursor at the first track.
	if got := a.filteredTrack(0).ID; got != "t2" {
		t.Fatalf("first playing track = %q, want t2", got)
	}
	if a.filteredLen() != 2 || a.filteredTrack(1).ID != "t3" {
		t.Fatalf("playback list = %v", localIDs(a))
	}
	if a.cursorPos != 0 {
		t.Fatalf("cursorPos = %d, want 0", a.cursorPos)
	}
	if a.activeTab != tabPlaylist || a.depth != playlistDepthList {
		t.Fatalf("left playlist list: tab=%v depth=%v", a.activeTab, a.depth)
	}
	if a.shuffleIDs != nil {
		t.Fatal("shuffle sequence not invalidated by playlist play")
	}
}

func TestPlaylistListPlayClearsFilterAndUsesRealPlaylist(t *testing.T) {
	a, _ := playlistPlayTestApp(t)
	a.searchInput.SetValue("mix")
	a.applyPlaylistListFilter()
	if a.playlistListViewLen() != 1 {
		t.Fatalf("filtered len = %d, want 1", a.playlistListViewLen())
	}
	cmd := a.handlePlaylistListKey(runeMsg("P"))
	if cmd == nil {
		t.Fatal("P under filter returned nil")
	}
	if a.plListFiltered != nil || a.plListQuery != "" || a.searchInput.Value() != "" {
		t.Fatalf("list filter not cleared: %q %v %q", a.plListQuery, a.plListFiltered, a.searchInput.Value())
	}
	a.Update(cmd())
	if got := a.filteredTrack(0).ID; got != "t2" {
		t.Fatalf("first track = %q, want t2", got)
	}
}

func TestPlaylistListPlayEmptyShowsError(t *testing.T) {
	a, _ := playlistPlayTestApp(t)
	a.currentTrack = &a.tracks[0]
	before := a.currentTrack.ID
	a.listCursor = playlistPlayCursor(t, a, "Empty")
	cmd := a.handlePlaylistListKey(runeMsg("P"))
	if cmd == nil {
		t.Fatal("P on empty playlist returned nil command")
	}
	msg := cmd()
	a.Update(msg)
	if a.currentTrack == nil || a.currentTrack.ID != before {
		t.Fatal("empty playlist play changed the current track")
	}
	if a.statusMsg == "" {
		t.Fatal("empty playlist play did not report an error")
	}
}

func TestPlaylistListPlayKeymapAndREADME(t *testing.T) {
	a := testApp()
	if got, ok := registry.Resolve([]Scope{scopePlaylistList, scopeGlobal}, runeMsg("P"), a); !ok || got != actionPlaylistPlay {
		t.Fatalf("P in playlist list resolved to %q ok=%v, want %s", got, ok, actionPlaylistPlay)
	}
	if got, ok := registry.Resolve([]Scope{scopePlaylistList, scopeGlobal}, runeMsg("enter"), a); !ok || got != actionOpenPlaylist {
		t.Fatalf("Enter in playlist list resolved to %q ok=%v, want %s", got, ok, actionOpenPlaylist)
	}
	if got, ok := registry.Resolve([]Scope{scopeLocalTracks, scopeTracklist, scopeGlobal}, runeMsg("P"), a); ok && got == actionPlaylistPlay {
		t.Fatal("P resolved to playlist.play outside playlist list")
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Play playlist from top") {
		t.Fatal("README key table missing Play playlist from top")
	}
}
