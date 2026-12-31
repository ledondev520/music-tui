package main

import (
	"bytes"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func TestParseArgsQueuePlaylistSortLimit(t *testing.T) {
	var out, errOut bytes.Buffer
	accept := [][]string{
		{"--search-queue", "s:X", "--sort-by", "title", "--limit", "2"},
		{"--queue-playlist", "Road", "--sort-by", "title", "--limit", "1"},
		{"--queue-playlist-next", "Road", "--sort-by", "duration", "--limit", "1"},
		{"--create-playlist", "New", "--query", "s:X", "--sort-by", "title", "--limit", "2"},
	}
	for _, args := range accept {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || cli.sortBy == "" || cli.historyLimit <= 0 {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	reject := [][]string{
		{"--search-queue", "x", "--sort-by", "nope"},
		{"--queue-playlist", "Road", "--limit", "0"},
		{"--queue-playlist-next", "Road", "--sort-by", "nope"},
		{"--create-playlist", "New", "--query", "s:X", "--limit", "-1"},
	}
	for _, args := range reject {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunQueuePlaylistSortLimit(t *testing.T) {
	st, road := seedPlaylistCLIStore(t)
	for i, id := range []string{"c", "a", "b"} {
		if err := st.AddTrackToPlaylist(road.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	// Search queue, sorted by title, limited to 2: Alpha, Beta queued in order.
	if code := runSearchTracks(st, "a", true, false, "title", 2, &out, &errOut); code != 0 || out.String() != "Queued 2 tracks\n" {
		t.Fatalf("search-queue sorted limit code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runSearchTracks(st, "a", true, false, "title", 2, &out, &errOut); code != 0 || out.String() != "Queued 0 tracks\n" {
		t.Fatalf("search-queue repeat out=%q", out.String())
	}

	// Queue from playlist, sorted by title, limited to 1: only Alpha queued.
	st2, road2 := seedPlaylistCLIStore(t)
	for i, id := range []string{"c", "a", "b"} {
		if err := st2.AddTrackToPlaylist(road2.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	out.Reset()
	if code := runQueueFromPlaylist(st2, "Road", false, "", "title", 1, true, &out, &errOut); code != 0 || out.String() != "Would queue 1 tracks from Road\n" {
		t.Fatalf("queue-playlist dry-run out=%q", out.String())
	}
	out.Reset()
	if code := runQueueFromPlaylist(st2, "Road", true, "", "title", 1, false, &out, &errOut); code != 0 || out.String() != "Queued 1 tracks from Road\n" {
		t.Fatalf("queue-playlist-next out=%q", out.String())
	}
	raw, _ := st2.GetSetting(store.KeyQueueIDs)
	ids := parseQueueIDs(raw)
	if len(ids) != 1 || ids[0] != "a" {
		t.Fatalf("queue after sorted limit = %v, want [a]", ids)
	}

	// Create playlist with query, sorted + limited: two tracks Alpha, Beta.
	out.Reset()
	if code := runCreatePlaylist(st2, "Sorted", nil, "a", "title", 2, false, &out, &errOut); code != 0 || out.String() != "Created playlist Sorted (2 tracks)\n" {
		t.Fatalf("create sorted limit code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	pl, err := st2.GetPlaylistByName("Sorted")
	if err != nil {
		t.Fatal(err)
	}
	tracks, _ := st2.GetPlaylistTracks(pl.ID)
	if len(tracks) != 2 || tracks[0].ID != "a" || tracks[1].ID != "b" {
		t.Fatalf("sorted playlist tracks = %+v", tracks)
	}
	// --track path order is unaffected by --sort-by/--limit.
	out.Reset()
	if code := runCreatePlaylist(st2, "Paths", []string{"/m/c.mp3", "/m/a.mp3"}, "", "title", 1, false, &out, &errOut); code != 0 {
		t.Fatalf("create by paths code=%d stderr=%q", code, errOut.String())
	}
	pl2, _ := st2.GetPlaylistByName("Paths")
	tracks2, _ := st2.GetPlaylistTracks(pl2.ID)
	if len(tracks2) != 2 || tracks2[0].ID != "c" || tracks2[1].ID != "a" {
		t.Fatalf("path-created playlist order changed: %+v", tracks2)
	}
}
