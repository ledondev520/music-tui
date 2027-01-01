package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func playlistClearTrimStore(t *testing.T) (*store.Store, string, string) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "pct.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	dir := t.TempDir()
	for i, id := range []string{"a", "b", "c", "d"} {
		p := filepath.Join(dir, id+".mp3")
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := st.UpsertTrack(library.Track{ID: id, Path: p, Title: id}, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "b", "c", "d"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	return st, pl.ID, dir
}

func TestParseArgsPlaylistClearTrim(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--clear-playlist", "Road"},
		{"--clear-playlist", "Road", "--dry-run"},
		{"--trim-playlist", "Road", "--to-position", "2"},
		{"--trim-playlist", "Road", "--to-position", "0", "--dry-run"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 {
			t.Fatalf("%v: cli=%+v stderr=%q", args, cli, errOut.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, flag := range []string{"--clear-playlist", "--trim-playlist"} {
		if !bytes.Contains(out.Bytes(), []byte(flag)) {
			t.Fatalf("help missing %s", flag)
		}
	}
	for _, args := range [][]string{
		{"--clear-playlist"},
		{"--clear-playlist", "  "},
		{"--trim-playlist"},
		{"--trim-playlist", "Road"},
		{"--trim-playlist", " ", "--to-position", "0"},
		{"--trim-playlist", "Road", "--to-position", "-1"},
		{"--clear-playlist", "Road", "--trim-playlist", "Road", "--to-position", "0"},
		{"--clear-playlist", "Road", "--stats"},
		{"--trim-playlist", "Road", "--to-position", "0", "--stats"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunClearPlaylist(t *testing.T) {
	st, plID, _ := playlistClearTrimStore(t)
	var out, errOut bytes.Buffer
	if code := runClearPlaylist(st, "Road", true, &out, &errOut); code != 0 || out.String() != "Would clear 4 tracks from Road\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if n, _ := st.PlaylistTrackCount(plID); n != 4 {
		t.Fatalf("dry changed playlist: %d", n)
	}
	out.Reset()
	if code := runClearPlaylist(st, "Road", false, &out, &errOut); code != 0 || out.String() != "Cleared 4 tracks from Road\n" {
		t.Fatalf("clear: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if n, _ := st.PlaylistTrackCount(plID); n != 0 {
		t.Fatalf("playlist not empty: %d", n)
	}
	out.Reset()
	if code := runClearPlaylist(st, "Road", false, &out, &errOut); code != 0 || out.String() != "Cleared 0 tracks from Road\n" {
		t.Fatalf("repeat: code=%d out=%q", code, out.String())
	}
	out.Reset()
	errOut.Reset()
	if code := runClearPlaylist(st, "Missing", false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing: code=%d err=%q", code, errOut.String())
	}
}

func TestRunTrimPlaylist(t *testing.T) {
	st, plID, _ := playlistClearTrimStore(t)
	var out, errOut bytes.Buffer
	if code := runTrimPlaylist(st, "Road", 2, true, &out, &errOut); code != 0 || out.String() != "Would remove 2 tracks from Road\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if n, _ := st.PlaylistTrackCount(plID); n != 4 {
		t.Fatalf("dry changed playlist: %d", n)
	}
	out.Reset()
	if code := runTrimPlaylist(st, "Road", 2, false, &out, &errOut); code != 0 || out.String() != "Removed 2 tracks from Road\n" {
		t.Fatalf("trim: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if got := playlistInsertIDs(t, st); got != "a,b" {
		t.Fatalf("order after trim = %s, want a,b", got)
	}
	// Position beyond end removes nothing.
	out.Reset()
	if code := runTrimPlaylist(st, "Road", 99, false, &out, &errOut); code != 0 || out.String() != "Removed 0 tracks from Road\n" {
		t.Fatalf("beyond: code=%d out=%q", code, out.String())
	}
	// Position 0 empties the playlist.
	out.Reset()
	if code := runTrimPlaylist(st, "Road", 0, false, &out, &errOut); code != 0 || out.String() != "Removed 2 tracks from Road\n" {
		t.Fatalf("zero: code=%d out=%q", code, out.String())
	}
	if n, _ := st.PlaylistTrackCount(plID); n != 0 {
		t.Fatalf("playlist not empty: %d", n)
	}
	out.Reset()
	errOut.Reset()
	if code := runTrimPlaylist(st, "Missing", 0, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing: code=%d err=%q", code, errOut.String())
	}
}
