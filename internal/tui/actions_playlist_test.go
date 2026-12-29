package tui

import (
	"path/filepath"
	"reflect"
	"testing"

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
	if msg := a.cmdToggleFavorite(library.Track{ID: "t"})().(noopMsg); msg == (noopMsg{}) {
		// noopMsg is an empty struct; just ensure the call returns safely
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
