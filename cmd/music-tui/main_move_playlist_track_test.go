package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func seedRoadABC(t *testing.T) *store.Store {
	t.Helper()
	st, road := seedPlaylistCLIStore(t)
	for i, id := range []string{"a", "b", "c"} {
		if err := st.AddTrackToPlaylist(road.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	return st
}

func roadTrackIDs(t *testing.T, st *store.Store) string {
	t.Helper()
	pl, err := st.GetPlaylistByName("Road")
	if err != nil {
		t.Fatal(err)
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]string, 0, len(tracks))
	for i := range tracks {
		ids = append(ids, tracks[i].ID)
	}
	return strings.Join(ids, ",")
}

func TestParseArgsMovePlaylistTrack(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--move-playlist-track", "Road", "--track", "/m/c.mp3", "--to-position", "0"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.movePlaylistTrack != "Road" || len(cli.playlistTrackPaths) != 1 || cli.toPosition != 0 {
		t.Fatalf("cli = %+v stderr=%q", cli, errOut.String())
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--move-playlist-track") {
		t.Fatalf("help missing --move-playlist-track")
	}
	for _, args := range [][]string{
		{"--move-playlist-track", "Road", "--track", "/m/a.mp3"},
		{"--move-playlist-track", "Road", "--track", "/m/a.mp3", "--to-position", "-1"},
		{"--move-playlist-track", "Road", "--to-position", "0"},
		{"--move-playlist-track", "Road", "--track", "/m/a.mp3", "--track", "/m/b.mp3", "--to-position", "0"},
		{"--move-playlist-track", "", "--track", "/m/a.mp3", "--to-position", "0"},
		{"--move-playlist-track", "Road", "--track", "/m/a.mp3", "--to-position", "0", "--stats"},
		{"--move-playlist-track", "Road", "--track", "/m/a.mp3", "--to-position", "0", "--move-playlist", "Road"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunMovePlaylistTrack(t *testing.T) {
	st := seedRoadABC(t)
	var out, errOut bytes.Buffer
	if code := runMovePlaylistTrack(st, "Road", []string{"/m/c.mp3"}, 0, false, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr=%q", code, errOut.String())
	}
	if out.String() != "Moved Gamma to position 1\n" {
		t.Fatalf("stdout = %q", out.String())
	}
	if got := roadTrackIDs(t, st); got != "c,a,b" {
		t.Fatalf("order = %s", got)
	}
	// Dry-run clamps to the end without writing.
	out.Reset()
	if code := runMovePlaylistTrack(st, "Road", []string{"/m/a.mp3"}, 99, true, &out, &errOut); code != 0 {
		t.Fatalf("dry-run code = %d stderr=%q", code, errOut.String())
	}
	if out.String() != "Would move Alpha to position 3\n" {
		t.Fatalf("dry-run stdout = %q", out.String())
	}
	if got := roadTrackIDs(t, st); got != "c,a,b" {
		t.Fatalf("dry-run changed order: %s", got)
	}
	// Clamped real move to the end.
	out.Reset()
	if code := runMovePlaylistTrack(st, "Road", []string{"/m/c.mp3"}, 99, false, &out, &errOut); code != 0 {
		t.Fatalf("end move code = %d stderr=%q", code, errOut.String())
	}
	if out.String() != "Moved Gamma to position 3\n" || roadTrackIDs(t, st) != "a,b,c" {
		t.Fatalf("end move out=%q order=%s", out.String(), roadTrackIDs(t, st))
	}
	// Unknown playlist, unknown track and a library track not in the playlist fail with exit 1.
	if err := st.UpsertTrack(library.Track{ID: "x", Path: "/m/x.mp3", Title: "Xray"}, 99); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		path string
	}{
		{"Nope", "/m/a.mp3"},
		{"Road", "/m/missing.mp3"},
		{"Road", "/m/x.mp3"},
	} {
		out.Reset()
		errOut.Reset()
		if code := runMovePlaylistTrack(st, tc.name, []string{tc.path}, 0, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
			t.Fatalf("%+v: code=%d stderr=%q", tc, code, errOut.String())
		}
	}
	if got := roadTrackIDs(t, st); got != "a,b,c" {
		t.Fatalf("order after errors = %s", got)
	}
}
