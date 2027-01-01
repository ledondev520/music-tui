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

func queueInsertSearchStore(t *testing.T) (*store.Store, string) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "qis.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	dir := t.TempDir()
	for i, spec := range []struct{ id, title, genre string }{
		{"a", "Alpha", "Rock"},
		{"b", "Bravo", "Jazz"},
		{"c", "Charlie", "Jazz"},
		{"d", "Delta", "Jazz"},
		{"e", "Echo", "Jazz"},
	} {
		p := filepath.Join(dir, spec.id+".mp3")
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := st.UpsertTrack(library.Track{ID: spec.id, Path: p, Title: spec.title, Genre: spec.genre}, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	if err := saveQueueIDs(st, []string{"a", "b", "c"}); err != nil {
		t.Fatal(err)
	}
	return st, dir
}

func queueIDsString(t *testing.T, st *store.Store) string {
	t.Helper()
	raw, err := st.GetSetting(store.KeyQueueIDs)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestParseArgsQueueInsertSearch(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--queue-insert-search", "g:Jazz", "--to-index", "1"},
		{"--queue-insert-search", "g:Jazz", "--queue-insert-search", "t:Delta", "--to-index", "0"},
		{"--queue-insert-search", "g:Jazz", "--sort-by", "title", "--limit", "2", "--to-index", "0", "--dry-run"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || len(cli.queueInsertSearch) == 0 || !cli.toIndexSet {
			t.Fatalf("%v: cli=%+v stderr=%q", args, cli, errOut.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(errOut.String()+out.String(), "--queue-insert-search") {
		t.Fatal("help missing --queue-insert-search")
	}
	for _, args := range [][]string{
		{"--queue-insert-search"},
		{"--queue-insert-search", ""},
		{"--queue-insert-search", "  "},
		{"--queue-insert-search", "g:Jazz"},
		{"--queue-insert-search", "g:Jazz", "--to-index", "-1"},
		{"--queue-insert-search", "g:Jazz", "--to-index", "0", "--queue-move", "/m/a.mp3"},
		{"--queue-insert-search", "g:Jazz", "--to-index", "0", "--queue-insert", "/m/d.mp3"},
		{"--queue-insert-search", "g:Jazz", "--to-index", "0", "--stats"},
		{"--to-index", "0"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunQueueInsertSearch(t *testing.T) {
	st, _ := queueInsertSearchStore(t)
	var out, errOut bytes.Buffer
	// Matches b, c, d, e; b and c are already queued, so d, e insert at 1.
	if code := runQueueInsertSearch(st, []string{"g:Jazz"}, "", 0, 1, false, &out, &errOut); code != 0 || out.String() != "Inserted 2 tracks into the queue at position 2\n" {
		t.Fatalf("insert: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if got := queueIDsString(t, st); got != `["a","d","e","b","c"]` {
		t.Fatalf("queue = %s", got)
	}
	// dry-run unchanged.
	out.Reset()
	if code := runQueueInsertSearch(st, []string{"g:Jazz"}, "", 0, 0, true, &out, &errOut); code != 0 || out.String() != "Would insert 0 tracks into the queue at position 1\n" {
		t.Fatalf("dry: code=%d out=%q", code, out.String())
	}
	if got := queueIDsString(t, st); got != `["a","d","e","b","c"]` {
		t.Fatalf("dry changed queue = %s", got)
	}
	// Sort and limit: title asc over Jazz = Bravo, Charlie, Delta, Echo;
	// limit 4, none inserted (all queued). Fresh queue for sort order check.
	st2, _ := queueInsertSearchStore(t)
	if err := saveQueueIDs(st2, []string{"a"}); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runQueueInsertSearch(st2, []string{"g:Jazz"}, "title", 2, 0, false, &out, &errOut); code != 0 || out.String() != "Inserted 2 tracks into the queue at position 1\n" {
		t.Fatalf("sort limit: code=%d out=%q", code, out.String())
	}
	if got := queueIDsString(t, st2); got != `["b","c","a"]` {
		t.Fatalf("sorted queue = %s, want [b,c,a]", got)
	}
	// Multiple queries union without duplicates, order by query then sort.
	out.Reset()
	if err := saveQueueIDs(st2, []string{"a"}); err != nil {
		t.Fatal(err)
	}
	if code := runQueueInsertSearch(st2, []string{"t:Delta", "t:Bravo"}, "", 0, 99, false, &out, &errOut); code != 0 || out.String() != "Inserted 2 tracks into the queue at position 2\n" {
		t.Fatalf("multi query: code=%d out=%q", code, out.String())
	}
	if got := queueIDsString(t, st2); got != `["a","d","b"]` {
		t.Fatalf("multi queue = %s, want [a,d,b]", got)
	}
	// Negation query excludes terms.
	out.Reset()
	if err := saveQueueIDs(st2, []string{"a"}); err != nil {
		t.Fatal(err)
	}
	if code := runQueueInsertSearch(st2, []string{"g:Jazz -t:Delta -t:Echo"}, "", 0, 0, false, &out, &errOut); code != 0 || out.String() != "Inserted 2 tracks into the queue at position 1\n" {
		t.Fatalf("negation: code=%d out=%q", code, out.String())
	}
}
