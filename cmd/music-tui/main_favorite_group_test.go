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

func favoriteGroupStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "fg.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for i, spec := range []struct {
		id, title, artist, albumArtist, album, genre string
	}{
		{"a", "Alpha", "Alice", "Alice", "First", "Jazz"},
		{"b", "Bravo", "alice", "", "first", "jazz"},
		{"c", "Charlie", "Carl", "Carl", "Hit", "Rock"},
		{"d", "Dune", "Dana", "Dee", "Duo", "Jazz"},
	} {
		p := filepath.Join(dir, spec.id+".mp3")
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := st.UpsertTrack(library.Track{
			ID: spec.id, Path: p, Title: spec.title, Artist: spec.artist,
			AlbumArtist: spec.albumArtist, Album: spec.album, Genre: spec.genre,
		}, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	return st
}

func TestParseArgsFavoriteGroup(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--favorite-group", "genre=Jazz"},
		{"--favorite-group", "genre=Jazz", "--favorite-group", "artist=Alice"},
		{"--favorite-group", "Album=First", "--dry-run"},
		{"--favorite-group", "album_artist=Alice"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || len(cli.favoriteGroup) == 0 {
			t.Fatalf("%v: cli=%+v stderr=%q", args, cli, errOut.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--favorite-group") {
		t.Fatal("help missing --favorite-group")
	}
	for _, args := range [][]string{
		{"--favorite-group"},
		{"--favorite-group", "genre="},
		{"--favorite-group", "=Jazz"},
		{"--favorite-group", "mood=happy"},
		{"--favorite-group", "genre"},
		{"--favorite-group", "genre=Jazz", "--stats"},
		{"--favorite-group", "genre=Jazz", "--favorite", "/m/a.mp3"},
		{"--favorite-group", "genre=Jazz", "--unfavorite", "/m/a.mp3"},
		{"--favorite-group", "genre=Jazz", "--favorite-search", "x"},
		{"--favorite-group", "genre=Jazz", "--unfavorite-search", "x"},
		{"--favorite-group", "genre=Jazz", "--favorite-playlist", "Road"},
		{"--favorite-group", "genre=Jazz", "--unfavorite-playlist", "Road"},
		{"--favorite-group", "genre=Jazz", "--list-favorites"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunFavoriteGroup(t *testing.T) {
	st := favoriteGroupStore(t)
	var out, errOut bytes.Buffer
	// Genre jazz matches a, b, d (case-insensitive) -> none favorited -> add all.
	if code := runFavoriteGroup(st, []string{"genre=jazz"}, true, &out, &errOut); code != 0 || out.String() != "Would favorite 3 tracks\n" {
		t.Fatalf("dry add: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if got := favoriteList(t, st); got != "" {
		t.Fatalf("dry changed favorites: %s", got)
	}
	out.Reset()
	if code := runFavoriteGroup(st, []string{"genre=jazz"}, false, &out, &errOut); code != 0 || out.String() != "Favorited 3 tracks\n" {
		t.Fatalf("add: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if got := favoriteList(t, st); got != "a,b,d" {
		t.Fatalf("favorites = %s, want a,b,d", got)
	}
	// Any favorited member -> remove every favorited member of the union.
	// Union of artist=Alice (a, b) and album=First (a, b) has a, b both fav.
	out.Reset()
	if code := runFavoriteGroup(st, []string{"artist=Alice", "album=first"}, false, &out, &errOut); code != 0 || out.String() != "Unfavorited 2 tracks\n" {
		t.Fatalf("remove union: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if got := favoriteList(t, st); got != "d" {
		t.Fatalf("favorites = %s, want d", got)
	}
	// artist falls back to album_artist (d has artist Dana); album_artist
	// matches the raw album artist only.
	out.Reset()
	if code := runFavoriteGroup(st, []string{"album_artist=Dee"}, false, &out, &errOut); code != 0 || out.String() != "Unfavorited 1 tracks\n" {
		t.Fatalf("album_artist: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if got := favoriteList(t, st); got != "" {
		t.Fatalf("favorites = %s, want empty", got)
	}
	// Unknown value matches nothing: no membership change.
	out.Reset()
	if code := runFavoriteGroup(st, []string{"genre=Polka"}, false, &out, &errOut); code != 0 || out.String() != "Favorited 0 tracks\n" {
		t.Fatalf("no match: code=%d out=%q", code, out.String())
	}
	if got := favoriteList(t, st); got != "" {
		t.Fatalf("no-match changed favorites: %s", got)
	}
	// Invalid selector through the runner exits 1 with an error.
	out.Reset()
	errOut.Reset()
	if code := runFavoriteGroup(st, []string{"mood=happy"}, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("invalid: code=%d err=%q", code, errOut.String())
	}
}
