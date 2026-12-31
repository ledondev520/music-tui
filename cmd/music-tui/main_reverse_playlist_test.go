package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func TestParseArgsReversePlaylist(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--reverse-playlist", "Road", "--dry-run"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.reversePlaylist != "Road" || !cli.dryRun {
		t.Fatalf("cli = %+v stderr=%q", cli, errOut.String())
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--reverse-playlist") {
		t.Fatalf("help missing --reverse-playlist")
	}
	for _, args := range [][]string{
		{"--reverse-playlist", ""},
		{"--reverse-playlist", "Road", "--stats"},
		{"--reverse-playlist", "Road", "--shuffle-playlist", "Road"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunReversePlaylist(t *testing.T) {
	st, road := seedPlaylistCLIStore(t)
	for i, id := range []string{"a", "b", "c"} {
		if err := st.AddTrackToPlaylist(road.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	if code := runReversePlaylist(st, "Road", true, &out, &errOut); code != 0 || out.String() != "Would reverse 3 tracks in Road\n" {
		t.Fatalf("dry-run code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	before, _ := st.GetPlaylistTracks(road.ID)
	if len(before) != 3 || before[0].ID != "a" {
		t.Fatalf("dry-run changed order: %+v", before)
	}
	out.Reset()
	if code := runReversePlaylist(st, "Road", false, &out, &errOut); code != 0 || out.String() != "Reversed 3 tracks in Road\n" {
		t.Fatalf("reverse code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	after, _ := st.GetPlaylistTracks(road.ID)
	if len(after) != 3 || after[0].ID != "c" || after[1].ID != "b" || after[2].ID != "a" {
		t.Fatalf("order after reverse = %+v", after)
	}
	out.Reset()
	if code := runReversePlaylist(st, "Missing", false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing code=%d stderr=%q", code, errOut.String())
	}
	// Favorites is accepted case-insensitively and displays as Favorites.
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "a", 0); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runReversePlaylist(st, "FAVORITES", false, &out, &errOut); code != 0 || out.String() != "Reversed 1 tracks in Favorites\n" {
		t.Fatalf("favorites code=%d out=%q", code, out.String())
	}
}

func TestStoreReversePlaylist(t *testing.T) {
	st, err := store.Open(t.TempDir() + "/rev.db")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	pl, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.ReversePlaylist(pl.ID); err != nil {
		t.Fatalf("reverse empty: %v", err)
	}
	if err := st.ReversePlaylist(""); err != nil {
		t.Fatalf("reverse empty id: %v", err)
	}
}
