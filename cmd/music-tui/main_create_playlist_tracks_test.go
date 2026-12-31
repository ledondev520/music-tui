package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseArgsCreatePlaylistWithTracks(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--create-playlist", "Road", "--track", "/m/a.mp3", "--track", "/m/b.mp3"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.createPlaylist != "Road" || len(cli.playlistTrackPaths) != 2 {
		t.Fatalf("cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--create-playlist <name>") || !strings.Contains(out.String(), "--create-playlist (repeatable)") {
		t.Fatalf("help text missing create-playlist track hint")
	}
	for _, args := range [][]string{
		{"--track", "/m/a.mp3"},
		{"--create-playlist", "Road", "--playlist-add", "Road", "--track", "/m/a.mp3"},
		{"--create-playlist", "Road", "--playlist-remove", "Road", "--track", "/m/a.mp3"},
		{"--create-playlist", "Road", "--stats", "--track", "/m/a.mp3"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunCreatePlaylistWithTracks(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer

	// No tracks: unchanged summary and empty playlist.
	if code := runCreatePlaylist(st, "Empty", nil, "", "", 0, false, &out, &errOut); code != 0 || out.String() != "Created playlist Empty\n" {
		t.Fatalf("empty code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runCreatePlaylist(st, "Fresh", []string{"/m/b.mp3", "/m/a.mp3"}, "", "", 0, false, &out, &errOut); code != 0 || out.String() != "Created playlist Fresh (2 tracks)\n" {
		t.Fatalf("with tracks code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	pl, err := st.GetPlaylistByName("Fresh")
	if err != nil {
		t.Fatal(err)
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 2 || tracks[0].ID != "b" || tracks[1].ID != "a" {
		t.Fatalf("fresh tracks = %+v", tracks)
	}

	// Duplicate paths collapse to one track; existing name gets a suffix.
	out.Reset()
	if code := runCreatePlaylist(st, "Fresh", []string{"/m/a.mp3", "/m/a.mp3"}, "", "", 0, false, &out, &errOut); code != 0 || out.String() != "Created playlist Fresh (2) (1 tracks)\n" {
		t.Fatalf("dup code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}

	// Unknown path aborts without creating the playlist.
	out.Reset()
	errOut.Reset()
	if code := runCreatePlaylist(st, "Aborted", []string{"/m/a.mp3", "/m/missing.mp3"}, "", "", 0, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing path code=%d stderr=%q", code, errOut.String())
	}
	if _, err := st.GetPlaylistByName("Aborted"); err == nil {
		t.Fatal("playlist Aborted was created despite unknown path")
	}

	// Reserved name still rejected before resolving paths.
	out.Reset()
	errOut.Reset()
	if code := runCreatePlaylist(st, "favorites", []string{"/m/a.mp3"}, "", "", 0, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("favorites code=%d stderr=%q", code, errOut.String())
	}
	if _, err := st.GetPlaylistByName("Favorites playlist"); err == nil {
		t.Fatal("unexpected favorites playlist row")
	}
}
