package tui

import (
	"path/filepath"
	"reflect"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func openActionTestStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	return st
}

func TestToggleAndCheckFavorite(t *testing.T) {
	st := openActionTestStore(t)
	a := &App{st: st}
	track := library.Track{ID: "t1", Path: "/m/t1.mp3", Title: "Title"}

	msg := a.cmdToggleFavorite(track)().(favoriteChangedMsg)
	if !msg.isFavorite || msg.trackID != "t1" {
		t.Fatalf("toggle on msg = %+v", msg)
	}
	chk := a.cmdCheckFavorite("t1")().(favoriteChangedMsg)
	if !chk.isFavorite {
		t.Fatal("favorite not reported after add")
	}
	msg = a.cmdToggleFavorite(track)().(favoriteChangedMsg)
	if msg.isFavorite {
		t.Fatalf("toggle off msg = %+v", msg)
	}
	chk = a.cmdCheckFavorite("t1")().(favoriteChangedMsg)
	if chk.isFavorite {
		t.Fatal("favorite still reported after remove")
	}
}

func TestFavoriteWithNilStore(t *testing.T) {
	a := &App{}
	// noopMsg is an empty struct; just ensure the call returns safely.
	if _, ok := a.cmdToggleFavorite(library.Track{ID: "t"})().(noopMsg); !ok {
		t.Fatal("cmdToggleFavorite with nil store did not return noopMsg")
	}
	chk := a.cmdCheckFavorite("t")().(favoriteChangedMsg)
	if chk.isFavorite || chk.trackID != "t" {
		t.Fatalf("niL store check = %+v", chk)
	}
}

func TestPlayPlaylistErrorsAndStartPos(t *testing.T) {
	st := openActionTestStore(t)
	a := &App{st: st}

	empty, err := st.CreatePlaylist("Empty")
	if err != nil {
		t.Fatal(err)
	}
	msg := a.cmdPlayPlaylist(empty.ID, 0)().(playlistPlayMsg)
	if msg.err == nil {
		t.Fatal("empty playlist should return error")
	}

	for _, id := range []string{"a", "b"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/m/" + id + ".mp3", Title: id}, 1); err != nil {
			t.Fatal(err)
		}
		if err := st.AddTrackToPlaylist(empty.ID, id, 0); err != nil {
			t.Fatal(err)
		}
	}
	msg = a.cmdPlayPlaylist(empty.ID, 99)().(playlistPlayMsg)
	if msg.err != nil {
		t.Fatalf("unexpected error: %v", msg.err)
	}
	if len(msg.tracks) != 2 || msg.startPos != 0 {
		t.Fatalf("msg = %+v, want 2 tracks from pos 0", msg)
	}

	aNoStore := &App{}
	if _, ok := aNoStore.cmdPlayPlaylist(empty.ID, 0)().(noopMsg); !ok {
		t.Fatal("nil store should return noopMsg")
	}
}

func TestShellSplit(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"", nil},
		{"  --sf2 gameboy ", []string{"--sf2", "gameboy"}},
		{`--sf2 "my soundfont"`, []string{"--sf2", "my soundfont"}},
		{`'single quoted' token`, []string{"single quoted", "token"}},
		{`unclosed "quote here`, []string{"unclosed", "quote here"}},
	}
	for _, tc := range cases {
		if got := shellSplit(tc.in); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("shellSplit(%q) = %#v, want %#v", tc.in, got, tc.want)
		}
	}
}

func TestPlaylistCommandsRoundTrip(t *testing.T) {
	st := openActionTestStore(t)
	a := &App{st: st}

	msg := a.cmdCreatePlaylist("Road")().(playlistsLoadedMsg)
	if msg.err != nil {
		t.Fatalf("create err: %v", msg.err)
	}
	var id string
	for _, p := range msg.playlists {
		if p.Name == "Road" {
			id = p.ID
		}
	}
	if id == "" {
		t.Fatalf("created playlist missing: %+v", msg.playlists)
	}

	if err := st.UpsertTrack(library.Track{ID: "t1", Path: "/m/t1.mp3", Title: "T"}, 1); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(id, "t1", 0); err != nil {
		t.Fatal(err)
	}
	tracks := a.cmdLoadPlaylistTracks(id)().(playlistTracksLoadedMsg)
	if tracks.err != nil || len(tracks.tracks) != 1 || tracks.count != 1 {
		t.Fatalf("load tracks msg = %+v", tracks)
	}

	ren := a.cmdRenamePlaylist(id, "Trip")().(playlistsLoadedMsg)
	if ren.err != nil || ren.successMsg == "" {
		t.Fatalf("rename msg = %+v", ren)
	}
	found := false
	for _, p := range ren.playlists {
		if p.ID == id && p.Name == "Trip" {
			found = true
		}
	}
	if !found {
		t.Fatalf("renamed playlist missing: %+v", ren.playlists)
	}

	del := a.cmdDeletePlaylist(id)().(playlistsLoadedMsg)
	if del.err != nil {
		t.Fatalf("delete err: %v", del.err)
	}
	for _, p := range del.playlists {
		if p.ID == id {
			t.Fatalf("deleted playlist still listed: %+v", del.playlists)
		}
	}
}

func TestPlaylistCommandsNilStore(t *testing.T) {
	a := &App{}
	if msg, ok := a.cmdCreatePlaylist("x")().(playlistsLoadedMsg); !ok || msg.err != nil {
		t.Fatalf("nil store create = %+v", msg)
	}
	if msg, ok := a.cmdDeletePlaylist("x")().(playlistsLoadedMsg); !ok || msg.err != nil {
		t.Fatalf("nil store delete = %+v", msg)
	}
	if msg, ok := a.cmdRenamePlaylist("x", "y")().(playlistsLoadedMsg); !ok || msg.err != nil {
		t.Fatalf("nil store rename = %+v", msg)
	}
	if msg, ok := a.cmdLoadPlaylistTracks("x")().(playlistTracksLoadedMsg); !ok || msg.err != nil {
		t.Fatalf("nil store load = %+v", msg)
	}
}

func TestChip8CacheKey(t *testing.T) {
	a := chip8CacheKey("/music/one.mp3", "")
	b := chip8CacheKey("/music/two.mp3", "")
	if len(a) != 16 || len(b) != 16 {
		t.Fatalf("key lengths = %d, %d; want 16", len(a), len(b))
	}
	if a == b {
		t.Fatal("different paths should produce different keys")
	}
	if chip8CacheKey("/music/one.mp3", "") != a {
		t.Fatal("cache key must be deterministic")
	}
	if chip8CacheKey("/music/one.mp3", "--sf2 gameboy") == a {
		t.Fatal("different p2chip options should produce different keys")
	}
	if chip8CacheKey("/music/one.mp3", "--sf2 gameboy") == chip8CacheKey("/music/one.mp3", "--sf2 nes") {
		t.Fatal("distinct options must not collide")
	}
}

func TestPlaylistTrackCommandsRoundTrip(t *testing.T) {
	st := openActionTestStore(t)
	a := &App{st: st}
	pl, err := st.CreatePlaylist("Mix")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"a", "b", "c"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/m/" + id + ".mp3", Title: id}, 1); err != nil {
			t.Fatal(err)
		}
		if err := st.AddTrackToPlaylist(pl.ID, id, 0); err != nil {
			t.Fatal(err)
		}
	}

	msg := a.cmdMoveTrack(pl.ID, "a", 1)().(playlistTracksLoadedMsg)
	if msg.err != nil || msg.count != 3 {
		t.Fatalf("move msg = %+v", msg)
	}
	tracks, _ := st.GetPlaylistTracks(pl.ID)
	if len(tracks) != 3 || tracks[0].ID != "b" || tracks[1].ID != "a" || tracks[2].ID != "c" {
		t.Fatalf("order after move = %+v, want [b a c]", tracks)
	}

	msg = a.cmdRemoveTrackFromPlaylist(pl.ID, "a")().(playlistTracksLoadedMsg)
	if msg.err != nil || msg.count != 2 {
		t.Fatalf("remove msg = %+v", msg)
	}

	msg = a.cmdInsertTrackAt(pl.ID, "a", 0)().(playlistTracksLoadedMsg)
	if msg.err != nil || msg.count != 3 {
		t.Fatalf("insert msg = %+v", msg)
	}
	tracks, _ = st.GetPlaylistTracks(pl.ID)
	if tracks[0].ID != "a" {
		t.Fatalf("order after insert = %+v, want a first", tracks)
	}
}

func TestPlaylistTrackCommandsNilStore(t *testing.T) {
	a := &App{}
	for name, cmd := range map[string]tea.Cmd{
		"move":   a.cmdMoveTrack("p", "a", 1),
		"insert": a.cmdInsertTrackAt("p", "a", 0),
		"remove": a.cmdRemoveTrackFromPlaylist("p", "a"),
	} {
		msg, ok := cmd().(playlistTracksLoadedMsg)
		if !ok || msg.err != nil || len(msg.tracks) != 0 {
			t.Fatalf("%s nil store msg = %+v", name, msg)
		}
	}
	msg := a.cmdLoadPlaylists()().(playlistsLoadedMsg)
	if msg.err != nil || len(msg.playlists) != 0 {
		t.Fatalf("nil store load playlists = %+v", msg)
	}
}
