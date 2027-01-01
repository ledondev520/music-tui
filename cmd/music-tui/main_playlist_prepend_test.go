package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func playlistIDList(t *testing.T, st *store.Store, id string) string {
	t.Helper()
	tracks, err := st.GetPlaylistTracks(id)
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]string, len(tracks))
	for i := range tracks {
		ids[i] = tracks[i].ID
	}
	return strings.Join(ids, ",")
}

func TestParseArgsPlaylistPrepend(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--playlist-prepend", "Road", "--track", "/m/a.mp3"},
		{"--playlist-prepend", "Road", "--track", "/m/a.mp3", "--dry-run"},
		{"--prepend-playlist", "Source", "--into-playlist", "Target"},
		{"--prepend-playlist", "Source", "--into-playlist", "Target", "--query", "g:Jazz", "--sort-by", "title", "--limit", "2", "--dry-run"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 {
			t.Fatalf("%v: cli=%+v stderr=%q", args, cli, errOut.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--playlist-prepend", "--prepend-playlist"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %s", want)
		}
	}
	for _, args := range [][]string{
		{"--playlist-prepend"},
		{"--playlist-prepend", "  ", "--track", "/m/a.mp3"},
		{"--playlist-prepend", "Road"},
		{"--playlist-prepend", "Road", "--track", "/m/a.mp3", "--playlist-add", "Road", "--track", "/m/b.mp3"},
		{"--playlist-prepend", "Road", "--track", "/m/a.mp3", "--playlist-remove", "Road", "--track", "/m/b.mp3"},
		{"--playlist-prepend", "Road", "--track", "/m/a.mp3", "--stats"},
		{"--prepend-playlist"},
		{"--prepend-playlist", "  ", "--into-playlist", "Target"},
		{"--prepend-playlist", "Source"},
		{"--prepend-playlist", "Source", "--into-playlist", "  "},
		{"--prepend-playlist", "Source", "--into-playlist", "Source"},
		{"--prepend-playlist", "Source", "--into-playlist", "Target", "--merge-playlist", "Source"},
		{"--prepend-playlist", "Source", "--into-playlist", "Target", "--stats"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func libraryTrack(id, title string) library.Track {
	return library.Track{ID: id, Path: "/m/" + id + ".mp3", Title: title}
}

func TestRunPlaylistPrepend(t *testing.T) {
	st := openTestStore(t)
	if err := st.UpsertTrack(libraryTrack("a", "Alpha"), 1); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertTrack(libraryTrack("b", "Bravo"), 2); err != nil {
		t.Fatal(err)
	}
	road, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(road.ID, "b", 0); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runPlaylistPrepend(st, "Road", []string{"/m/a.mp3"}, true, &out, &errOut); code != 0 || out.String() != "Would prepend 1 tracks to Road\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if got := playlistIDList(t, st, road.ID); got != "b" {
		t.Fatalf("dry changed order: %s", got)
	}
	out.Reset()
	if code := runPlaylistPrepend(st, "Road", []string{"/m/a.mp3", "/m/b.mp3"}, false, &out, &errOut); code != 0 || out.String() != "Prepended 1 tracks to Road\n" {
		t.Fatalf("prepend: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if got := playlistIDList(t, st, road.ID); got != "a,b" {
		t.Fatalf("order = %s, want a,b", got)
	}
	out.Reset()
	errOut.Reset()
	if code := runPlaylistPrepend(st, "Missing", []string{"/m/a.mp3"}, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("unknown playlist: code=%d err=%q", code, errOut.String())
	}
}

func TestRunPrependPlaylist(t *testing.T) {
	st := openTestStore(t)
	for i, id := range []string{"a", "b", "c"} {
		if err := st.UpsertTrack(libraryTrack(id, strings.ToUpper(id)), int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	src, err := st.CreatePlaylist("Source")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "b"} {
		if err := st.AddTrackToPlaylist(src.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	dst, err := st.CreatePlaylist("Target")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"b", "c"} {
		if err := st.AddTrackToPlaylist(dst.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	if code := runPrependPlaylist(st, "Source", "Target", "", "", 0, true, &out, &errOut); code != 0 || out.String() != "Would prepend 1 tracks into Target\n" {
		t.Fatalf("dry existing: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runPrependPlaylist(st, "Source", "Target", "", "", 0, false, &out, &errOut); code != 0 || out.String() != "Prepended 1 tracks into Target\n" {
		t.Fatalf("existing: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if got := playlistIDList(t, st, dst.ID); got != "a,b,c" {
		t.Fatalf("Target order = %s, want a,b,c", got)
	}
	// Missing destination is created with source tracks.
	out.Reset()
	if code := runPrependPlaylist(st, "Source", "Fresh", "", "", 0, true, &out, &errOut); code != 0 || out.String() != "Would prepend 2 tracks into Fresh\n" {
		t.Fatalf("dry fresh: code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := runPrependPlaylist(st, "Source", "Fresh", "", "", 0, false, &out, &errOut); code != 0 || out.String() != "Prepended 2 tracks into Fresh\n" {
		t.Fatalf("fresh: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	fresh, err := st.GetPlaylistByName("Fresh")
	if err != nil {
		t.Fatal(err)
	}
	if got := playlistIDList(t, st, fresh.ID); got != "a,b" {
		t.Fatalf("Fresh order = %s, want a,b", got)
	}
	// Query filters the source tracks prepended.
	out.Reset()
	if code := runPrependPlaylist(st, "Source", "Target", "t:B", "", 0, false, &out, &errOut); code != 0 || out.String() != "Prepended 0 tracks into Target\n" {
		t.Fatalf("filtered: code=%d out=%q", code, out.String())
	}
}
