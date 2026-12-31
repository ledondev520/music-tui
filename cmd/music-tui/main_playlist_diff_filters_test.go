package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestParseArgsPlaylistDiffFilters(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--playlist-diff", "A", "--against-playlist", "B", "--query", "s:X", "--sort-by", "title", "--limit", "1"},
		{"--playlist-diff-json", "A", "--against-playlist", "B", "--common", "--query", "t:alp", "--sort-by", "artist_album", "--limit", "2"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--playlist-diff", "A", "--against-playlist", "B", "--sort-by", "genre"},
		{"--playlist-diff", "A", "--against-playlist", "B", "--limit", "0"},
		{"--playlist-diff", "A", "--against-playlist", "B", "--query", " "},
		{"--playlist-diff-json", "A", "--against-playlist", "B", "--sort-by", "nope"},
		{"--playlist-diff-json", "A", "--against-playlist", "B", "--limit", "-1"},
		{"--playlist-diff-json", "A", "--against-playlist", "B", "--query", ""},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunPlaylistDiffFilters(t *testing.T) {
	st, road := seedPlaylistCLIStore(t)
	if err := st.RenamePlaylist(road.ID, "A"); err != nil {
		t.Fatal(err)
	}
	a, _ := st.GetPlaylistByName("A")
	b, _ := st.CreatePlaylist("B")
	for i, id := range []string{"a", "b", "c"} {
		if err := st.AddTrackToPlaylist(a.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	for i, id := range []string{"b", "c"} {
		if err := st.AddTrackToPlaylist(b.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	// A-only includes a (Alpha, artist X) and... check with query s:X.
	if code := runPlaylistDiff(st, "A", "B", false, false, "s:X", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "X\tAlpha\t/m/a.mp3\n1 tracks in A only\n" {
		t.Fatalf("diff query out=%q", out.String())
	}
	out.Reset()
	if code := runPlaylistDiff(st, "A", "B", true, false, "", "title", 1, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if !strings.HasSuffix(out.String(), "1 common tracks\n") || !strings.Contains(out.String(), "\t") {
		t.Fatalf("diff sort limit out=%q", out.String())
	}
	out.Reset()
	if code := runPlaylistDiffJSON(st, "A", "B", true, false, "", "title", 1, &out, &errOut); code != 0 {
		t.Fatalf("json code=%d stderr=%q", code, errOut.String())
	}
	var res playlistDiffJSONResult
	if err := json.Unmarshal(out.Bytes(), &res); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if res.Mode != "common" || res.Count != 1 || len(res.Tracks) != 1 || res.Source != "A" || res.Target != "B" {
		t.Fatalf("json res = %+v", res)
	}
	out.Reset()
	if code := runPlaylistDiffJSON(st, "A", "B", false, false, "s:X", "title", 1, &out, &errOut); code != 0 {
		t.Fatalf("json query code=%d", code)
	}
	res = playlistDiffJSONResult{}
	if err := json.Unmarshal(out.Bytes(), &res); err != nil || res.Count != 1 || res.Tracks[0].ID != "a" || res.Mode != "source_only" {
		t.Fatalf("json query res = %+v err=%v", res, err)
	}
	out.Reset()
	if code := runPlaylistDiff(st, "A", "B", false, false, "zzz", "", 0, &out, &errOut); code != 0 || out.String() != "0 tracks in A only\n" {
		t.Fatalf("no match out=%q", out.String())
	}
}
