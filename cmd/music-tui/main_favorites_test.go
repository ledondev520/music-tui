package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestParseArgsFavorites(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--favorite", "/m/a.mp3"},
		{"--favorite", "/m/a.mp3", "--favorite", "/m/b.mp3", "--dry-run"},
		{"--unfavorite", "/m/a.mp3"},
		{"--unfavorite", "/m/a.mp3", "--dry-run"},
		{"--list-favorites"},
		{"--list-favorites-json"},
		{"--list-favorites", "--query", "alpha", "--sort-by", "title", "--limit", "2"},
		{"--list-favorites-json", "--query", "alpha"},
		{"--clear-favorites"},
		{"--clear-favorites", "--dry-run"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 {
			t.Fatalf("%v: cli=%+v stderr=%q", args, cli, errOut.String())
		}
	}
	cli := parseArgsFull([]string{"--favorite", "/m/a.mp3", "--favorite", "/m/b.mp3"}, &out, &errOut)
	if len(cli.favoritePaths) != 2 || cli.favoritePaths[1] != "/m/b.mp3" {
		t.Fatalf("favoritePaths = %v", cli.favoritePaths)
	}
	for _, args := range [][]string{
		{"--favorite"},
		{"--favorite", ""},
		{"--unfavorite"},
		{"--unfavorite", " "},
		{"--favorite", "/m/a.mp3", "--list-favorites"},
		{"--unfavorite", "/m/a.mp3", "--favorite", "/m/b.mp3"},
		{"--clear-favorites", "--list-favorites-json"},
		{"--list-favorites", "--list-favorites-json"},
		{"--clear-favorites", "--clear-queue"},
		{"--dry-run", "--list-favorites"},
		{"--list-favorites", "--sort-by", "bogus"},
		{"--list-favorites", "--limit", "0"},
	} {
		var o, e bytes.Buffer
		if got := parseArgsFull(args, &o, &e); got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got code=%d stderr=%q", args, got.code, e.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, f := range []string{"--favorite", "--unfavorite", "--list-favorites", "--list-favorites-json", "--clear-favorites"} {
		if !strings.Contains(out.String(), f) {
			t.Fatalf("help missing %s", f)
		}
	}
}

func TestRunFavoriteTracks(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	// Dry run previews without changing membership.
	if code := runFavoriteTracks(st, []string{"/m/a.mp3", "/m/a.mp3", "/m/b.mp3"}, true, true, &out, &errOut); code != 0 {
		t.Fatalf("dry run code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Would favorite 2 tracks\n" {
		t.Fatalf("dry run out = %q", out.String())
	}
	if in, _ := st.IsTrackInPlaylist("favorites", "a"); in {
		t.Fatal("dry run changed favorites")
	}
	out.Reset()
	if code := runFavoriteTracks(st, []string{"/m/a.mp3", "/m/a.mp3", "/m/b.mp3"}, true, false, &out, &errOut); code != 0 {
		t.Fatalf("add code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Favorited 2 tracks\n" {
		t.Fatalf("add out = %q", out.String())
	}
	// Favoriting again changes nothing.
	out.Reset()
	if code := runFavoriteTracks(st, []string{"/m/a.mp3"}, true, false, &out, &errOut); code != 0 || out.String() != "Favorited 0 tracks\n" {
		t.Fatalf("re-add: code=%d out=%q", code, out.String())
	}
	// Listing shows favorites in order with filters applied.
	out.Reset()
	if code := runListFavorites(st, "", "", "", 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("list code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Alpha") || !strings.Contains(out.String(), "Beta") || !strings.Contains(out.String(), "2 tracks") {
		t.Fatalf("list out = %q", out.String())
	}
	out.Reset()
	if code := runListFavorites(st, "", "alpha", "", 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("query list code=%d", code)
	}
	if strings.Contains(out.String(), "Beta") || !strings.Contains(out.String(), "1 tracks") {
		t.Fatalf("query list out = %q", out.String())
	}
	out.Reset()
	if code := runListFavoritesJSON(st, "", "title", 1, &out, &errOut); code != 0 {
		t.Fatalf("json list code=%d stderr=%q", code, errOut.String())
	}
	var js []playlistTrackJSON
	if err := json.Unmarshal(out.Bytes(), &js); err != nil {
		t.Fatalf("json: %v\n%s", err, out.String())
	}
	if len(js) != 1 || js[0].ID != "a" {
		t.Fatalf("json = %+v", js)
	}
	// Unfavorite one, dry-run then real.
	out.Reset()
	if code := runFavoriteTracks(st, []string{"/m/a.mp3", "/m/missing.mp3"}, false, true, &out, &errOut); code != 1 {
		t.Fatalf("unknown path code=%d", code)
	}
	errOut.Reset()
	out.Reset()
	if code := runFavoriteTracks(st, []string{"/m/a.mp3"}, false, true, &out, &errOut); code != 0 || out.String() != "Would unfavorite 1 tracks\n" {
		t.Fatalf("unfav dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runFavoriteTracks(st, []string{"/m/a.mp3"}, false, false, &out, &errOut); code != 0 || out.String() != "Unfavorited 1 tracks\n" {
		t.Fatalf("unfav: code=%d out=%q", code, out.String())
	}
	if in, _ := st.IsTrackInPlaylist("favorites", "a"); in {
		t.Fatal("a still favorited")
	}
	// Clear favorites: dry run then real.
	out.Reset()
	if code := runClearFavorites(st, true, &out, &errOut); code != 0 || out.String() != "Would clear 1 favorites\n" {
		t.Fatalf("clear dry: code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := runClearFavorites(st, false, &out, &errOut); code != 0 || out.String() != "Cleared 1 favorites\n" {
		t.Fatalf("clear: code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := runClearFavorites(st, false, &out, &errOut); code != 0 || out.String() != "Cleared 0 favorites\n" {
		t.Fatalf("clear empty: code=%d out=%q", code, out.String())
	}
}

func TestListFavoritesEmptyFreshStore(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	if code := runListFavoritesJSON(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("fresh json code=%d stderr=%q", code, errOut.String())
	}
	if strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("fresh json = %q", out.String())
	}
	out.Reset()
	if code := runListFavorites(st, "", "", "", 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("fresh text code=%d stderr=%q", code, errOut.String())
	}
	if strings.TrimSpace(out.String()) != "0 tracks" {
		t.Fatalf("fresh text = %q", out.String())
	}
}
