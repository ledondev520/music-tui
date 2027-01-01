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

func queuePlaylistInsertStore(t *testing.T) (*store.Store, string) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "qpi.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	dir := t.TempDir()
	paths := map[string]string{}
	for i, spec := range []struct{ id, title, genre string }{
		{"a", "Alpha", "Rock"},
		{"b", "Bravo", "Rock"},
		{"c", "Cedar", "Jazz"},
		{"d", "Dune", "Jazz"},
		{"e", "Echo", "Jazz"},
	} {
		p := filepath.Join(dir, spec.id+".mp3")
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		paths[spec.id] = p
		if err := st.UpsertTrack(library.Track{ID: spec.id, Path: p, Title: spec.title, Genre: spec.genre}, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"c", "d", "e"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	if err := saveQueueIDs(st, []string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	return st, paths["d"]
}

func TestParseArgsQueuePlaylistInsert(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--queue-playlist-insert", "Road", "--to-index", "1"},
		{"--queue-playlist-insert", "Road", "--query", "g:Jazz", "--sort-by", "title", "--limit", "2", "--to-index", "0", "--dry-run"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || cli.queuePlaylistInsert != "Road" || !cli.toIndexSet {
			t.Fatalf("%v: cli=%+v stderr=%q", args, cli, errOut.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(errOut.String()+out.String(), "--queue-playlist-insert") {
		t.Fatal("help missing --queue-playlist-insert")
	}
	for _, args := range [][]string{
		{"--queue-playlist-insert"},
		{"--queue-playlist-insert", ""},
		{"--queue-playlist-insert", "  ", "--to-index", "0"},
		{"--queue-playlist-insert", "Road"},
		{"--queue-playlist-insert", "Road", "--to-index", "-1"},
		{"--queue-playlist-insert", "Road", "--to-index", "0", "--queue-playlist", "Road"},
		{"--queue-playlist-insert", "Road", "--to-index", "0", "--queue-playlist-next", "Road"},
		{"--queue-playlist-insert", "Road", "--to-index", "0", "--queue-move", "/m/a.mp3"},
		{"--queue-playlist-insert", "Road", "--to-index", "0", "--queue-insert", "/m/a.mp3"},
		{"--queue-playlist-insert", "Road", "--to-index", "0", "--queue-insert-search", "x"},
		{"--queue-playlist-insert", "Road", "--to-index", "0", "--stats"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunQueuePlaylistInsert(t *testing.T) {
	st, _ := queuePlaylistInsertStore(t)
	var out, errOut bytes.Buffer
	// Road = c, d, e; queue = a, b. Insert at 1 -> a, c, d, e, b.
	if code := runQueuePlaylistInsert(st, "Road", "", "", 0, 1, false, &out, &errOut); code != 0 || out.String() != "Inserted 3 tracks into the queue at position 2\n" {
		t.Fatalf("insert: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if got := queueIDsString(t, st); got != `["a","c","d","e","b"]` {
		t.Fatalf("queue = %s", got)
	}
	// Dry run previews and does not change the queue.
	out.Reset()
	if code := runQueuePlaylistInsert(st, "Road", "", "", 0, 0, true, &out, &errOut); code != 0 || out.String() != "Would insert 0 tracks into the queue at position 1\n" {
		t.Fatalf("dry: code=%d out=%q", code, out.String())
	}
	if got := queueIDsString(t, st); got != `["a","c","d","e","b"]` {
		t.Fatalf("dry changed queue = %s", got)
	}
	// Query filter + limit + skip existing: queue = a, b with A already queued.
	if err := saveQueueIDs(st, []string{"a"}); err != nil {
		t.Fatal(err)
	}
	// Road tracks matching Jazz: c, d, e; sort title asc -> Cedar, Dune, Echo; limit 2 -> c, d. None queued, insert at 0.
	out.Reset()
	if code := runQueuePlaylistInsert(st, "Road", "g:Jazz", "title", 2, 0, false, &out, &errOut); code != 0 || out.String() != "Inserted 2 tracks into the queue at position 1\n" {
		t.Fatalf("filtered: code=%d out=%q", code, out.String())
	}
	if got := queueIDsString(t, st); got != `["c","d","a"]` {
		t.Fatalf("filtered queue = %s, want [c,d,a]", got)
	}
	// Query matching an already queued track skips it.
	out.Reset()
	if err := saveQueueIDs(st, []string{"a", "c"}); err != nil {
		t.Fatal(err)
	}
	if code := runQueuePlaylistInsert(st, "Road", "t:Cedar", "", 0, 1, false, &out, &errOut); code != 0 || out.String() != "Inserted 0 tracks into the queue at position 2\n" {
		t.Fatalf("skip existing: code=%d out=%q", code, out.String())
	}
	// Index beyond the end appends.
	out.Reset()
	if err := saveQueueIDs(st, []string{"a"}); err != nil {
		t.Fatal(err)
	}
	if code := runQueuePlaylistInsert(st, "Road", "t:Dune", "", 0, 99, false, &out, &errOut); code != 0 || out.String() != "Inserted 1 tracks into the queue at position 2\n" {
		t.Fatalf("append: code=%d out=%q", code, out.String())
	}
	if got := queueIDsString(t, st); got != `["a","d"]` {
		t.Fatalf("appended queue = %s, want [a,d]", got)
	}
	// Unknown playlist exits 1.
	out.Reset()
	errOut.Reset()
	if code := runQueuePlaylistInsert(st, "Missing", "", "", 0, 0, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing playlist: code=%d err=%q", code, errOut.String())
	}
}
