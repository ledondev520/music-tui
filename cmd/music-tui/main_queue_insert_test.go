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

func queueInsertStore(t *testing.T) (*store.Store, string) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "qi.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	dir := t.TempDir()
	for i, spec := range []struct{ id, title string }{{"a", "Alpha"}, {"b", "Bravo"}, {"c", "Charlie"}, {"d", "Delta"}} {
		p := filepath.Join(dir, spec.id+".mp3")
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := st.UpsertTrack(library.Track{ID: spec.id, Path: p, Title: spec.title}, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	if err := saveQueueIDs(st, []string{"a", "b", "c"}); err != nil {
		t.Fatal(err)
	}
	return st, dir
}

func TestParseArgsQueueInsert(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--queue-insert", "/m/d.mp3", "--to-index", "1"},
		{"--queue-insert", "/m/d.mp3", "--queue-insert", "/m/e.mp3", "--to-index", "0"},
		{"--queue-insert", "/m/d.mp3", "--to-index", "0", "--dry-run"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || len(cli.queueInsert) == 0 {
			t.Fatalf("%v: cli=%+v stderr=%q", args, cli, errOut.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--queue-insert") {
		t.Fatal("help missing --queue-insert")
	}
	for _, args := range [][]string{
		{"--queue-insert"},
		{"--queue-insert", ""},
		{"--queue-insert", "  "},
		{"--queue-insert", "/m/d.mp3"},
		{"--queue-insert", "/m/d.mp3", "--to-index", "-1"},
		{"--to-index", "0"},
		{"--queue-insert", "/m/d.mp3", "--to-index", "0", "--queue-move", "/m/a.mp3"},
		{"--queue-insert", "/m/d.mp3", "--to-index", "0", "--stats"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunQueueInsertAt(t *testing.T) {
	st, _ := queueInsertStore(t)
	d := filepath.Join(filepath.Dir(mustPath(t, st, "d")), "d.mp3")
	a := mustPath(t, st, "a")
	c := mustPath(t, st, "c")
	var out, errOut bytes.Buffer
	if code := runQueueInsertAt(st, []string{d}, 1, false, &out, &errOut); code != 0 || out.String() != "Inserted 1 tracks into the queue at position 2\n" {
		t.Fatalf("insert: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["a","d","b","c"]` {
		t.Fatalf("queue = %q", raw)
	}
	// Already-queued IDs are skipped; the index clamps to the end.
	out.Reset()
	if code := runQueueInsertAt(st, []string{a, c}, 99, false, &out, &errOut); code != 0 || out.String() != "Inserted 0 tracks into the queue at position 5\n" {
		t.Fatalf("dup: code=%d out=%q", code, out.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["a","d","b","c"]` {
		t.Fatalf("queue after dup = %q", raw)
	}
	// Dry run does not write.
	out.Reset()
	if code := runQueueInsertAt(st, []string{c}, 0, true, &out, &errOut); code != 0 || out.String() != "Would insert 0 tracks into the queue at position 1\n" {
		t.Fatalf("dry: code=%d out=%q", code, out.String())
	}
	// Unknown path fails without writing.
	out.Reset()
	errOut.Reset()
	if code := runQueueInsertAt(st, []string{"/m/nope.mp3"}, 0, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("unknown: code=%d err=%q", code, errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["a","d","b","c"]` {
		t.Fatalf("queue after error = %q", raw)
	}
}

func mustPath(t *testing.T, st *store.Store, id string) string {
	t.Helper()
	tracks, err := st.AllTracks()
	if err != nil {
		t.Fatal(err)
	}
	for i := range tracks {
		if tracks[i].ID == id {
			return tracks[i].Path
		}
	}
	t.Fatalf("missing track %s", id)
	return ""
}
