package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func favoritesSearchStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "fs.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	for i, tr := range []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "So What", Artist: "Miles", Genre: "Jazz"},
		{ID: "b", Path: "/m/b.mp3", Title: "So What (Live)", Artist: "Miles", Genre: "Jazz"},
		{ID: "c", Path: "/m/c.mp3", Title: "Thriller", Artist: "Michael", Genre: "Pop"},
		{ID: "d", Path: "/m/d.mp3", Title: "Blue in Green", Artist: "Miles", Genre: "Jazz"},
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "c", 0); err != nil {
		t.Fatal(err)
	}
	return st
}

func favoriteIDs(t *testing.T, st *store.Store) string {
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

func TestParseArgsFavoriteSearch(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--favorite-search", "g:jazz -live"},
		{"--favorite-search", "jazz", "--favorite-search", "rock"},
		{"--unfavorite-search", "s:miles"},
		{"--unfavorite-search", "s:miles", "--dry-run"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 {
			t.Fatalf("%v: cli=%+v stderr=%q", args, cli, errOut.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--favorite-search", "--unfavorite-search"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %s", want)
		}
	}
	for _, args := range [][]string{
		{"--favorite-search"},
		{"--favorite-search", ""},
		{"--favorite-search", "  "},
		{"--unfavorite-search"},
		{"--unfavorite-search", " "},
		{"--favorite-search", "jazz", "--unfavorite-search", "rock"},
		{"--favorite-search", "jazz", "--favorite", "/m/a.mp3"},
		{"--unfavorite-search", "jazz", "--unfavorite", "/m/a.mp3"},
		{"--favorite-search", "jazz", "--stats"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunFavoriteSearchMutation(t *testing.T) {
	st := favoritesSearchStore(t)
	var out, errOut bytes.Buffer
	// g:jazz -live matches "So What" (a) and "Blue in Green" (d); b is excluded.
	if code := runFavoriteSearchMutation(st, []string{"g:jazz -live"}, true, false, &out, &errOut); code != 0 || out.String() != "Favorited 2 tracks\n" {
		t.Fatalf("favorite: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if got := favoriteIDs(t, st); got != "c,d,a" {
		t.Fatalf("favorites = %s, want c,d,a", got)
	}
	// Repeating a query is idempotent.
	out.Reset()
	if code := runFavoriteSearchMutation(st, []string{"g:jazz -live", "thriller"}, true, false, &out, &errOut); code != 0 || out.String() != "Favorited 0 tracks\n" {
		t.Fatalf("repeat: code=%d out=%q", code, out.String())
	}
	// Union across queries and exclusion on unfavorite.
	out.Reset()
	if code := runFavoriteSearchMutation(st, []string{"s:miles", "t:thriller"}, false, false, &out, &errOut); code != 0 || out.String() != "Unfavorited 3 tracks\n" {
		t.Fatalf("unfavorite: code=%d out=%q", code, out.String())
	}
	if got := favoriteIDs(t, st); got != "" {
		t.Fatalf("favorites after unfavorite = %s, want empty", got)
	}
	// Dry run reports without writing (all three jazz tracks would be added).
	out.Reset()
	if code := runFavoriteSearchMutation(st, []string{"g:jazz"}, true, true, &out, &errOut); code != 0 || out.String() != "Would favorite 3 tracks\n" {
		t.Fatalf("dry: code=%d out=%q", code, out.String())
	}
	if got := favoriteIDs(t, st); got != "" {
		t.Fatalf("dry-run changed favorites: %s", got)
	}
	// A favorite present then removed by a dry unfavorite count.
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "c", 0); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runFavoriteSearchMutation(st, []string{"t:thriller"}, false, true, &out, &errOut); code != 0 || out.String() != "Would unfavorite 1 tracks\n" {
		t.Fatalf("dry unfavorite: code=%d out=%q", code, out.String())
	}
	if got := favoriteIDs(t, st); got != "c" {
		t.Fatalf("dry unfavorite changed favorites: %s", got)
	}
}
