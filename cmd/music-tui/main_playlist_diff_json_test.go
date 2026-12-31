package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

func TestParseArgsPlaylistDiffJSON(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--playlist-diff-json", "A", "--against-playlist", "B", "--common"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.playlistDiffJSON != "A" || cli.againstPlaylist != "B" || !cli.diffCommon {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--playlist-diff-json") {
		t.Fatalf("help missing --playlist-diff-json")
	}
	for _, args := range [][]string{
		{"--playlist-diff-json", "A"},
		{"--playlist-diff-json", ""},
		{"--playlist-diff-json", "A", "--against-playlist", ""},
		{"--playlist-diff-json", "A", "--against-playlist", "B", "--common", "--only-in-target"},
		{"--playlist-diff-json", "A", "--against-playlist", "B", "--playlist-diff", "A"},
		{"--playlist-diff-json", "A", "--against-playlist", "B", "--stats"},
		{"--common", "--against-playlist", "B"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunPlaylistDiffJSONModes(t *testing.T) {
	st, road := seedPlaylistCLIStore(t)
	if err := st.RenamePlaylist(road.ID, "A"); err != nil {
		t.Fatal(err)
	}
	a, err := st.GetPlaylistByName("A")
	if err != nil {
		t.Fatal(err)
	}
	b, err := st.CreatePlaylist("B")
	if err != nil {
		t.Fatal(err)
	}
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
	if err := st.UpsertTrack(library.Track{ID: "d", Path: "/m/d.mp3", Title: "Delta", Artist: "Z"}, 1); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(b.ID, "d", 2); err != nil {
		t.Fatal(err)
	}

	decode := func(common, onlyInTarget bool) (playlistDiffJSONResult, string) {
		t.Helper()
		var out, errOut bytes.Buffer
		if code := runPlaylistDiffJSON(st, "A", "B", common, onlyInTarget, "", "", 0, &out, &errOut); code != 0 {
			t.Fatalf("code=%d stderr=%q", code, errOut.String())
		}
		var res playlistDiffJSONResult
		if err := json.Unmarshal(out.Bytes(), &res); err != nil {
			t.Fatalf("invalid JSON %q: %v", out.String(), err)
		}
		return res, out.String()
	}

	res, raw := decode(false, false)
	if res.Source != "A" || res.Target != "B" || res.Mode != "source_only" || res.Count != 1 || len(res.Tracks) != 1 {
		t.Fatalf("source_only = %+v", res)
	}
	if res.Tracks[0].ID != "a" || res.Tracks[0].Artist != "X" || res.Tracks[0].Title != "Alpha" || res.Tracks[0].Path != "/m/a.mp3" || res.Tracks[0].Format != "MP3" {
		t.Fatalf("track = %+v", res.Tracks[0])
	}
	if !strings.Contains(raw, `"mode": "source_only"`) || !strings.HasSuffix(raw, "\n") {
		t.Fatalf("raw JSON shape = %q", raw)
	}

	res, _ = decode(true, false)
	if res.Mode != "common" || res.Count != 2 || len(res.Tracks) != 2 || res.Tracks[0].ID != "b" || res.Tracks[1].ID != "c" {
		t.Fatalf("common = %+v", res)
	}
	if res.Tracks[1].Artist != "Comp Artist" {
		t.Fatalf("album artist fallback = %q", res.Tracks[1].Artist)
	}

	res, _ = decode(false, true)
	if res.Mode != "target_only" || res.Count != 1 || res.Tracks[0].ID != "d" {
		t.Fatalf("target_only = %+v", res)
	}

	// No selection: packed JSON array must still be [] (not null).
	empty, err := st.CreatePlaylist("Empty")
	if err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runPlaylistDiffJSON(st, "A", empty.Name, true, false, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("empty code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), `"tracks": []`) || !strings.Contains(out.String(), `"count": 0`) {
		t.Fatalf("empty JSON = %q", out.String())
	}

	// Favorites resolves to its canonical display name.
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist("favorites", "a", 0); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runPlaylistDiffJSON(st, "FAVORITES", "A", false, true, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("favorites code=%d stderr=%q", code, errOut.String())
	}
	var fav playlistDiffJSONResult
	if err := json.Unmarshal(out.Bytes(), &fav); err != nil {
		t.Fatal(err)
	}
	if fav.Source != "Favorites" || fav.Mode != "target_only" || fav.Count != 2 {
		t.Fatalf("favorites result = %+v", fav)
	}

	// Missing playlist exits 1.
	errOut.Reset()
	if code := runPlaylistDiffJSON(st, "Missing", "A", false, false, "", "", 0, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing code=%d stderr=%q", code, errOut.String())
	}
	errOut.Reset()
	if code := runPlaylistDiffJSON(st, "A", "Missing", false, false, "", "", 0, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing target code=%d stderr=%q", code, errOut.String())
	}
}
