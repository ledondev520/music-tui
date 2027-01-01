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

func playlistInsertSearchStore(t *testing.T) (*store.Store, string, string, string, string) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "pis.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	paths := map[string]string{}
	for i, spec := range []struct{ id, title string }{
		{"a", "Alpha"},
		{"b", "Beta"},
		{"c", "Cedar"},
		{"d", "Dune"},
		{"e", "Echo"},
	} {
		p := filepath.Join(dir, spec.id+".mp3")
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		paths[spec.id] = p
		if err := st.UpsertTrack(library.Track{ID: spec.id, Path: p, Title: spec.title, Genre: "Jazz"}, int64(i+1)); err != nil {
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
	return st, paths["a"], paths["b"], paths["c"], paths["d"]
}

func TestParseArgsPlaylistInsertSearch(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--playlist-insert-search", "Road", "--query", "g:Jazz", "--to-position", "1"},
		{"--playlist-insert-search", "Road", "--query", "g:Jazz", "--sort-by", "title", "--limit", "2", "--to-position", "0", "--dry-run"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || cli.playlistInsertSearch != "Road" || cli.playlistInsertPosition != 1 && cli.playlistInsertPosition != 0 {
			t.Fatalf("%v: cli=%+v stderr=%q", args, cli, errOut.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(errOut.String()+out.String(), "--playlist-insert-search") {
		t.Fatal("help missing --playlist-insert-search")
	}
	for _, args := range [][]string{
		{"--playlist-insert-search"},
		{"--playlist-insert-search", "Road", "--query", "x"},
		{"--playlist-insert-search", " ", "--query", "x", "--to-position", "0"},
		{"--playlist-insert-search", "Road", "--to-position", "0"},
		{"--playlist-insert-search", "Road", "--query", "x", "--to-position", "-1"},
		{"--playlist-insert-search", "Road", "--query", "x", "--to-position", "0", "--playlist-add-search", "Road"},
		{"--playlist-insert-search", "Road", "--query", "x", "--to-position", "0", "--playlist-insert", "Road"},
		{"--playlist-insert-search", "Road", "--query", "x", "--to-position", "0", "--stats"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunPlaylistInsertSearch(t *testing.T) {
	st, _, _, _, _ := playlistInsertSearchStore(t)
	var out, errOut bytes.Buffer
	// Query matches a, c, d, e (all Jazz); a is already in the playlist and
	// gets skipped. Insert remaining matches at position 1 -> a, c, d, e, b.
	if code := runPlaylistInsertSearch(st, "Road", "g:Jazz", "", 0, 1, false, &out, &errOut); code != 0 || out.String() != "Inserted 3 tracks into Road at position 2\n" {
		t.Fatalf("insert search: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if got := playlistInsertIDs(t, st); got != "a,c,d,e,b" {
		t.Fatalf("order = %s, want a,c,d,e,b", got)
	}
	// Dry-run changes nothing and previews the count.
	out.Reset()
	if code := runPlaylistInsertSearch(st, "Road", "g:Jazz", "title", 2, 0, true, &out, &errOut); code != 0 || out.String() != "Would insert 0 tracks into Road at position 1\n" {
		t.Fatalf("dry: code=%d out=%q", code, out.String())
	}
	if got := playlistInsertIDs(t, st); got != "a,c,d,e,b" {
		t.Fatalf("dry changed order = %s", got)
	}
	// Sort by title and limit 2 -> Alpha, Beta; Alpha skipped, Beta exists too.
	// Use a fresh playlist to exercise sort+limit insertion order.
	pl, err := st.CreatePlaylist("Mix")
	if err != nil {
		t.Fatal(err)
	}
	_ = pl
	out.Reset()
	if code := runPlaylistInsertSearch(st, "Mix", "g:Jazz", "title", 2, 0, false, &out, &errOut); code != 0 || out.String() != "Inserted 2 tracks into Mix at position 1\n" {
		t.Fatalf("mix: code=%d out=%q", code, out.String())
	}
	var names []string
	for _, p := range mustPlaylists(t, st) {
		if p.Name == "Mix" {
			tracks, err := st.GetPlaylistTracks(p.ID)
			if err != nil {
				t.Fatal(err)
			}
			for _, tr := range tracks {
				names = append(names, tr.Title)
			}
		}
	}
	if strings.Join(names, ",") != "Alpha,Beta" {
		t.Fatalf("mix order = %v, want Alpha,Beta", names)
	}
	// Unknown playlist exits 1.
	out.Reset()
	errOut.Reset()
	if code := runPlaylistInsertSearch(st, "Missing", "g:Jazz", "", 0, 0, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing playlist: code=%d err=%q", code, errOut.String())
	}
}

func mustPlaylists(t *testing.T, st *store.Store) []store.Playlist {
	t.Helper()
	pls, err := st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	return pls
}
