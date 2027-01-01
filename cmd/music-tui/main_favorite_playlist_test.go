package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func favoritePlaylistStore(t *testing.T) (*store.Store, string) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "fp.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for i, id := range []string{"a", "b", "c"} {
		p := filepath.Join(dir, id+".mp3")
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := st.UpsertTrack(library.Track{ID: id, Path: p, Title: id}, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "b"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "a", 0); err != nil {
		t.Fatal(err)
	}
	return st, pl.ID
}

func favoriteList(t *testing.T, st *store.Store) string {
	t.Helper()
	tracks, err := st.GetPlaylistTracks(store.FavoritesPlaylistID)
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]string, len(tracks))
	for i := range tracks {
		ids[i] = tracks[i].ID
	}
	return strings.Join(ids, ",")
}

func TestParseArgsFavoritePlaylist(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--favorite-playlist", "Road"},
		{"--favorite-playlist", "Road", "--dry-run"},
		{"--unfavorite-playlist", "Road"},
		{"--unfavorite-playlist", "Road", "--dry-run"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || (cli.favoritePlaylist == "" && cli.unfavoritePlaylist == "") {
			t.Fatalf("%v: cli=%+v stderr=%q", args, cli, errOut.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, flag := range []string{"--favorite-playlist", "--unfavorite-playlist"} {
		if !strings.Contains(out.String(), flag) {
			t.Fatalf("help missing %s", flag)
		}
	}
	for _, args := range [][]string{
		{"--favorite-playlist"},
		{"--favorite-playlist", "  "},
		{"--unfavorite-playlist"},
		{"--unfavorite-playlist", " "},
		{"--favorite-playlist", "Road", "--unfavorite-playlist", "Road"},
		{"--favorite-playlist", "Road", "--favorite", "/m/a.mp3"},
		{"--favorite-playlist", "Road", "--favorite-search", "x"},
		{"--unfavorite-playlist", "Road", "--unfavorite-search", "x"},
		{"--favorite-playlist", "Road", "--stats"},
		{"--unfavorite-playlist", "Road", "--list-favorites"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunFavoritePlaylist(t *testing.T) {
	st, _ := favoritePlaylistStore(t)
	var out, errOut bytes.Buffer
	// Favorites has a; Road has a, b -> only b changes.
	if code := runFavoritePlaylist(st, "Road", true, true, &out, &errOut); code != 0 || out.String() != "Would favorite 1 tracks\n" {
		t.Fatalf("dry fav: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if got := favoriteList(t, st); got != "a" {
		t.Fatalf("dry changed favorites: %s", got)
	}
	out.Reset()
	if code := runFavoritePlaylist(st, "Road", true, false, &out, &errOut); code != 0 || out.String() != "Favorited 1 tracks\n" {
		t.Fatalf("fav: code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if got := favoriteList(t, st); got != "a,b" {
		t.Fatalf("favorites after fav = %s, want a,b", got)
	}
	out.Reset()
	if code := runFavoritePlaylist(st, "Road", false, true, &out, &errOut); code != 0 || out.String() != "Would unfavorite 2 tracks\n" {
		t.Fatalf("dry unfav: code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := runFavoritePlaylist(st, "Road", false, false, &out, &errOut); code != 0 || out.String() != "Unfavorited 2 tracks\n" {
		t.Fatalf("unfav: code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	if got := favoriteList(t, st); got != "" {
		t.Fatalf("favorites after unfav = %q, want empty", got)
	}
	out.Reset()
	errOut.Reset()
	if code := runFavoritePlaylist(st, "Missing", true, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing: code=%d err=%q", code, errOut.String())
	}
}
