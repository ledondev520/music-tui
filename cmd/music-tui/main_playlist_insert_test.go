package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func playlistInsertStore(t *testing.T) (*store.Store, string, string, string, string) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "pi.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	paths := map[string]string{}
	for i, spec := range []struct{ id, title string }{{"a", "Alpha"}, {"b", "Beta"}, {"c", "Gamma"}, {"d", "Delta"}} {
		p := filepath.Join(dir, spec.id+".mp3")
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		paths[spec.id] = p
		if err := st.UpsertTrack(library.Track{ID: spec.id, Path: p, Title: spec.title}, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "b"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	_ = pl
	return st, paths["a"], paths["b"], paths["c"], paths["d"]
}

func playlistInsertIDs(t *testing.T, st *store.Store) string {
	t.Helper()
	pls, err := st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range pls {
		if p.Name == "Road" {
			tracks, err := st.GetPlaylistTracks(p.ID)
			if err != nil {
				t.Fatal(err)
			}
			ids := make([]string, len(tracks))
			for i := range tracks {
				ids[i] = tracks[i].ID
			}
			return strings.Join(ids, ",")
		}
	}
	t.Fatal("Road playlist missing")
	return ""
}

func TestParseArgsPlaylistInsert(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--playlist-insert", "Road", "--track", "/m/d.mp3", "--to-position", "1"},
		{"--playlist-insert", "Road", "--track", "/m/c.mp3", "--track", "/m/d.mp3", "--to-position", "0", "--dry-run"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || cli.playlistInsert != "Road" || cli.playlistInsertPosition < 0 {
			t.Fatalf("%v: cli=%+v stderr=%q", args, cli, errOut.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--playlist-insert") {
		t.Fatal("help missing --playlist-insert")
	}
	for _, args := range [][]string{
		{"--playlist-insert"},
		{"--playlist-insert", ""},
		{"--playlist-insert", "Road", "--to-position", "0"},
		{"--playlist-insert", "Road", "--track", "/m/d.mp3"},
		{"--playlist-insert", "Road", "--track", "/m/d.mp3", "--to-position", "-1"},
		{"--playlist-insert", "Road", "--track", "/m/d.mp3", "--to-position", "0", "--playlist-add", "Road"},
		{"--playlist-insert", "Road", "--track", "/m/d.mp3", "--to-position", "0", "--stats"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunPlaylistInsertTracks(t *testing.T) {
	st, _, bPath, cPath, dPath := playlistInsertStore(t)
	var out, errOut bytes.Buffer
	if code := runPlaylistInsertTracks(st, "Road", []string{dPath}, 1, false, &out, &errOut); code != 0 || out.String() != "Inserted 1 tracks into Road at position 2\n" {
		t.Fatalf("insert: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if got := playlistInsertIDs(t, st); got != "a,d,b" {
		t.Fatalf("order = %s, want a,d,b", got)
	}
	// Multiple tracks keep parameter order; already-present B is skipped.
	out.Reset()
	if code := runPlaylistInsertTracks(st, "Road", []string{bPath, cPath, dPath}, 0, false, &out, &errOut); code != 0 || out.String() != "Inserted 1 tracks into Road at position 1\n" {
		t.Fatalf("multi: code=%d out=%q", code, out.String())
	}
	if got := playlistInsertIDs(t, st); got != "c,a,d,b" {
		t.Fatalf("order after multi = %s, want c,a,d,b", got)
	}
	// Dry run reports without writing.
	out.Reset()
	if code := runPlaylistInsertTracks(st, "Road", []string{cPath}, 0, true, &out, &errOut); code != 0 || out.String() != "Would insert 0 tracks into Road at position 1\n" {
		t.Fatalf("dry: code=%d out=%q", code, out.String())
	}
	// Beyond the end appends.
	out.Reset()
	if err := st.RemoveTrackFromPlaylist(mustPlaylistID(t, st), "c"); err != nil {
		t.Fatal(err)
	}
	if code := runPlaylistInsertTracks(st, "Road", []string{cPath}, 99, false, &out, &errOut); code != 0 || out.String() != "Inserted 1 tracks into Road at position 100\n" {
		t.Fatalf("append: code=%d out=%q", code, out.String())
	}
	if got := playlistInsertIDs(t, st); got != "a,d,b,c" {
		t.Fatalf("order after append = %s, want a,d,b,c", got)
	}
	// Unknown playlist and unknown path fail.
	out.Reset()
	errOut.Reset()
	if code := runPlaylistInsertTracks(st, "Missing", []string{cPath}, 0, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing playlist: code=%d err=%q", code, errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if code := runPlaylistInsertTracks(st, "Road", []string{"/m/nope.mp3"}, 0, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("unknown path: code=%d err=%q", code, errOut.String())
	}
}

func mustPlaylistID(t *testing.T, st *store.Store) string {
	t.Helper()
	pls, err := st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range pls {
		if p.Name == "Road" {
			return p.ID
		}
	}
	t.Fatal("Road missing")
	return ""
}
