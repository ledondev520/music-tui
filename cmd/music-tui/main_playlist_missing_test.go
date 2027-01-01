package main

import (
	"bytes"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func playlistMissingStore(t *testing.T) (*store.Store, string, string) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "pm.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	mk := func(id string) {
		p := filepath.Join(dir, id+".mp3")
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := st.UpsertTrack(library.Track{ID: id, Path: p, Title: id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []string{"a", "b", "c", "d", "e"} {
		mk(id)
	}
	road, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	mix, err := st.CreatePlaylist("Mix")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "b", "c"} {
		if err := st.AddTrackToPlaylist(road.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	for i, id := range []string{"d", "e"} {
		if err := st.AddTrackToPlaylist(mix.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	// Remove the tracks from the library while leaving their playlist rows
	// behind, recreating a database with dangling playlist entries.
	raw, err := sql.Open("sqlite3", st.Path())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = raw.Close() }()
	for _, id := range []string{"b", "d"} {
		if _, err := raw.Exec(`INSERT INTO playlist_tracks(playlist_id, track_id, position)
			SELECT playlist_id, 'ghost-' || ?, position + 100 FROM playlist_tracks WHERE track_id = ?`, id, id); err != nil {
			t.Fatal(err)
		}
		if _, err := raw.Exec(`DELETE FROM playlist_tracks WHERE track_id = ?`, id); err != nil {
			t.Fatal(err)
		}
		if _, err := raw.Exec(`DELETE FROM tracks WHERE id = ?`, id); err != nil {
			t.Fatal(err)
		}
	}
	return st, road.ID, mix.ID
}

func TestParseArgsPlaylistRemoveMissing(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--remove-missing-from-playlist", "Road"},
		{"--remove-missing-from-playlist", "Road", "--dry-run"},
		{"--remove-missing-from-all-playlists"},
		{"--remove-missing-from-all-playlists", "--dry-run"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 {
			t.Fatalf("%v: cli=%+v stderr=%q", args, cli, errOut.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, flag := range []string{"--remove-missing-from-playlist", "--remove-missing-from-all-playlists"} {
		if !strings.Contains(out.String(), flag) {
			t.Fatalf("help missing %s", flag)
		}
	}
	for _, args := range [][]string{
		{"--remove-missing-from-playlist"},
		{"--remove-missing-from-playlist", "  "},
		{"--remove-missing-from-playlist", "Road", "--remove-missing-from-all-playlists"},
		{"--remove-missing-from-playlist", "Road", "--stats"},
		{"--remove-missing-from-all-playlists", "--stats"},
		{"--remove-missing-from-all-playlists", "--clear-playlist", "Road"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunRemoveMissingFromPlaylist(t *testing.T) {
	st, _, _ := playlistMissingStore(t)
	var out, errOut bytes.Buffer
	if code := runRemoveMissingFromPlaylist(st, "Road", true, &out, &errOut); code != 0 || out.String() != "Would remove 1 missing tracks from Road\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runRemoveMissingFromPlaylist(st, "Road", false, &out, &errOut); code != 0 || out.String() != "Removed 1 missing tracks from Road\n" {
		t.Fatalf("run: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if got := playlistInsertIDs(t, st); got != "a,c" {
		t.Fatalf("road after = %s, want a,c", got)
	}
	out.Reset()
	if code := runRemoveMissingFromPlaylist(st, "Road", false, &out, &errOut); code != 0 || out.String() != "Removed 0 missing tracks from Road\n" {
		t.Fatalf("repeat: code=%d out=%q", code, out.String())
	}
	out.Reset()
	errOut.Reset()
	if code := runRemoveMissingFromPlaylist(st, "Missing", false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing: code=%d err=%q", code, errOut.String())
	}
}

func TestRunRemoveMissingFromAllPlaylists(t *testing.T) {
	st, _, _ := playlistMissingStore(t)
	var out, errOut bytes.Buffer
	if code := runRemoveMissingFromAllPlaylists(st, true, &out, &errOut); code != 0 {
		t.Fatalf("dry code=%d err=%q", code, errOut.String())
	}
	if out.String() != "Would remove 1 missing tracks from Road\nWould remove 1 missing tracks from Mix\nWould remove 2 missing tracks from 2 playlists\n" {
		t.Fatalf("dry out = %q", out.String())
	}
	out.Reset()
	if code := runRemoveMissingFromAllPlaylists(st, false, &out, &errOut); code != 0 {
		t.Fatalf("run code=%d err=%q", code, errOut.String())
	}
	if out.String() != "Removed 1 missing tracks from Road\nRemoved 1 missing tracks from Mix\nRemoved 2 missing tracks from 2 playlists\n" {
		t.Fatalf("run out = %q", out.String())
	}
	out.Reset()
	if code := runRemoveMissingFromAllPlaylists(st, false, &out, &errOut); code != 0 || out.String() != "Removed 0 missing tracks from 0 playlists\n" {
		t.Fatalf("repeat: code=%d out=%q", code, out.String())
	}
}
