package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func seedRoadQueryStore(t *testing.T) *store.Store {
	t.Helper()
	st, road := seedPlaylistCLIStore(t)
	for i, id := range []string{"a", "b", "c"} {
		if err := st.AddTrackToPlaylist(road.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	return st
}

func TestParseArgsPlaylistTracksQuery(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--playlist-tracks", "Road", "--query", "t:alp"},
		{"--playlist-tracks-json", "Road", "--query", "s:X"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || cli.exportQuery == "" {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--playlist-tracks", "Road", "--query", " "},
		{"--playlist-tracks-json", "Road", "--query", ""},
		{"--query", "x", "--stats"},
		{"--playlist-tracks", "Road", "--query", "x", "--stats"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunPlaylistTracksQueryFilter(t *testing.T) {
	st := seedRoadQueryStore(t)
	var out, errOut bytes.Buffer
	if code := runPlaylistTracks(st, "Road", "", "t:alp", "", 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr=%q", code, errOut.String())
	}
	if out.String() != "X\tAlpha\t/m/a.mp3\n1 tracks\n" {
		t.Fatalf("stdout = %q", out.String())
	}
	out.Reset()
	if code := runPlaylistTracks(st, "Road", "", "zzz", "", 0, false, false, false, &out, &errOut); code != 0 || out.String() != "0 tracks\n" {
		t.Fatalf("no match code=%d out=%q", code, out.String())
	}
	// Blank query keeps every track.
	out.Reset()
	if code := runPlaylistTracks(st, "Road", "", "", "", 0, false, false, false, &out, &errOut); code != 0 || !strings.HasSuffix(out.String(), "3 tracks\n") {
		t.Fatalf("blank query code=%d out=%q", code, out.String())
	}
	// JSON filtered to one track, then no match -> [].
	out.Reset()
	if code := runPlaylistTracksJSON(st, "Road", "s:Y", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("json code = %d stderr=%q", code, errOut.String())
	}
	var got []playlistTrackJSON
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || len(got) != 1 || got[0].ID != "b" {
		t.Fatalf("json = %+v err=%v", got, err)
	}
	out.Reset()
	if code := runPlaylistTracksJSON(st, "Road", "zzz", "", 0, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("json no match code=%d out=%q", code, out.String())
	}
}
