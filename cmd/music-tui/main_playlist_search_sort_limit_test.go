package main

import (
	"bytes"
	"testing"
)

func TestParseArgsPlaylistSearchMutationSortLimit(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--playlist-add-search", "Road", "--query", "s:X", "--sort-by", "title", "--limit", "2"},
		{"--playlist-remove-search", "Road", "--query", "s:X", "--sort-by", "title", "--limit", "1"},
		{"--playlist-remove-search", "Road", "--query", "s:X", "--limit", "1"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--playlist-add-search", "Road", "--query", "x", "--sort-by", "nope"},
		{"--playlist-remove-search", "Road", "--query", "x", "--limit", "0"},
		{"--playlist-add-search", "Road", "--query", "x", "--sort-by", "title", "--stats"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunPlaylistSearchMutationSortLimit(t *testing.T) {
	st, road := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	// Add search sorted by title, limited to 2 -> Alpha, Beta added in order.
	if code := runPlaylistSearchMutation(st, "Road", "a", "title", 2, true, false, &out, &errOut); code != 0 || out.String() != "Added 2 tracks to Road\n" {
		t.Fatalf("add sorted limit code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	tracks, _ := st.GetPlaylistTracks(road.ID)
	if len(tracks) != 2 || tracks[0].Title != "Alpha" || tracks[1].Title != "Beta" {
		t.Fatalf("road tracks = %+v", tracks)
	}
	// Dry-run remove sorted by title, limited to 1 -> would remove Alpha.
	out.Reset()
	if code := runPlaylistSearchMutation(st, "Road", "a", "title", 1, false, true, &out, &errOut); code != 0 || out.String() != "Would remove 1 tracks from Road\n" {
		t.Fatalf("dry-run remove code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	tracks, _ = st.GetPlaylistTracks(road.ID)
	if len(tracks) != 2 {
		t.Fatalf("dry-run changed playlist: %+v", tracks)
	}
	out.Reset()
	if code := runPlaylistSearchMutation(st, "Road", "a", "title", 1, false, false, &out, &errOut); code != 0 || out.String() != "Removed 1 tracks from Road\n" {
		t.Fatalf("remove code=%d out=%q", code, out.String())
	}
	tracks, _ = st.GetPlaylistTracks(road.ID)
	if len(tracks) != 1 || tracks[0].Title != "Beta" {
		t.Fatalf("road after remove = %+v", tracks)
	}
}
