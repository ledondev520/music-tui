package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func playlistOrderStore(t *testing.T) *store.Store {
	t.Helper()
	st := openTestStore(t)
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "b", "c"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/m/" + id + ".mp3", Title: id, Duration: time.Duration(i+1) * time.Second}, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	zeta, err := st.CreatePlaylist("Zeta")
	if err != nil {
		t.Fatal(err)
	}
	alpha, err := st.CreatePlaylist("Alpha")
	if err != nil {
		t.Fatal(err)
	}
	mid, err := st.CreatePlaylist("Mid")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(zeta.ID, "a", 0); err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "b", "c"} {
		if err := st.AddTrackToPlaylist(alpha.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	_ = mid
	return st
}

func playlistOrderNames(t *testing.T, st *store.Store) string {
	t.Helper()
	pls, err := st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, len(pls))
	for i := range pls {
		names[i] = pls[i].Name
	}
	return strings.Join(names, ",")
}

func TestParseArgsPlaylistOrder(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--sort-playlists", "--sort-by", "name"},
		{"--sort-playlists", "--sort-by", "tracks", "--sort-desc", "--dry-run"},
		{"--reverse-playlists"},
		{"--reverse-playlists", "--dry-run"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 {
			t.Fatalf("%v: cli=%+v stderr=%q", args, cli, errOut.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--sort-playlists", "--reverse-playlists"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %s", want)
		}
	}
	for _, args := range [][]string{
		{"--sort-playlists"},
		{"--sort-playlists", "--sort-by", "title"},
		{"--sort-playlists", "--sort-by", "name", "--stats"},
		{"--reverse-playlists", "--stats"},
		{"--reverse-playlists", "--sort-playlists", "--sort-by", "name"},
		{"--reverse-playlists", "--reverse-playlist", "Road"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunSortPlaylists(t *testing.T) {
	st := playlistOrderStore(t)
	var out, errOut bytes.Buffer
	if got := playlistOrderNames(t, st); got != "Favorites,Zeta,Alpha,Mid" {
		t.Fatalf("initial order = %s", got)
	}
	if code := runSortPlaylists(st, "name", true, &out, &errOut); code != 0 || out.String() != "Would sort 3 playlists\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if got := playlistOrderNames(t, st); got != "Favorites,Zeta,Alpha,Mid" {
		t.Fatalf("dry changed order: %s", got)
	}
	out.Reset()
	if code := runSortPlaylists(st, "name", false, &out, &errOut); code != 0 || out.String() != "Sorted 3 playlists\n" {
		t.Fatalf("sort name: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if got := playlistOrderNames(t, st); got != "Favorites,Alpha,Mid,Zeta" {
		t.Fatalf("after name sort = %s", got)
	}
	// tracks desc: Alpha (3) first, then Zeta (1) and Mid (0) tie -> stable.
	out.Reset()
	if code := runSortPlaylists(st, "tracks", false, &out, &errOut); code != 0 {
		t.Fatalf("sort tracks: code=%d err=%q", code, errOut.String())
	}
	if got := playlistOrderNames(t, st); got != "Favorites,Alpha,Zeta,Mid" {
		t.Fatalf("after tracks sort = %s", got)
	}
	// Reverse flips the non-Favorites order; Favorites stays first.
	out.Reset()
	if code := runReversePlaylists(st, true, &out, &errOut); code != 0 || out.String() != "Would reverse 3 playlists\n" {
		t.Fatalf("dry reverse: code=%d out=%q", code, out.String())
	}
	if got := playlistOrderNames(t, st); got != "Favorites,Alpha,Zeta,Mid" {
		t.Fatalf("dry reverse changed order: %s", got)
	}
	out.Reset()
	if code := runReversePlaylists(st, false, &out, &errOut); code != 0 || out.String() != "Reversed 3 playlists\n" {
		t.Fatalf("reverse: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if got := playlistOrderNames(t, st); got != "Favorites,Mid,Zeta,Alpha" {
		t.Fatalf("after reverse = %s", got)
	}
}
