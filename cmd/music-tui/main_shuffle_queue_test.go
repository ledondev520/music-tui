package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func TestParseArgsShuffleQueue(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--shuffle-queue"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.shuffleQueue || cli.dryRun {
		t.Fatalf("cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--shuffle-queue", "--dry-run"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.shuffleQueue || !cli.dryRun {
		t.Fatalf("dry-run cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--shuffle-queue") {
		t.Fatalf("help missing --shuffle-queue")
	}
	for _, args := range [][]string{
		{"--shuffle-queue", "--queue-reverse"},
		{"--shuffle-queue", "--stats"},
		{"--shuffle-queue", "--sort-queue", "--sort-by", "title"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func readQueueIDsForTest(t *testing.T, st *store.Store) []string {
	t.Helper()
	raw, err := st.GetSetting(store.KeyQueueIDs)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	if err := json.Unmarshal([]byte(raw), &ids); err != nil {
		t.Fatalf("queue JSON %q: %v", raw, err)
	}
	return ids
}

func TestRunShuffleQueue(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "shuffle.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	for i, id := range []string{"a", "b", "c", "d"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/m/" + id + ".mp3", Title: strings.ToUpper(id)}, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}

	// Empty queue: no-op, still prints summary.
	var out, errOut bytes.Buffer
	if code := runShuffleQueue(st, false, &out, &errOut); code != 0 || out.String() != "Shuffled 0 queued tracks\n" {
		t.Fatalf("empty code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runShuffleQueue(st, true, &out, &errOut); code != 0 || out.String() != "Would shuffle 0 queued tracks\n" {
		t.Fatalf("empty dry-run code=%d out=%q", code, out.String())
	}

	// Single entry: no-op summary.
	if err := st.SetSetting(store.KeyQueueIDs, `["a"]`); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runShuffleQueue(st, false, &out, &errOut); code != 0 || out.String() != "Shuffled 1 queued tracks\n" {
		t.Fatalf("single code=%d out=%q", code, out.String())
	}
	if got := readQueueIDsForTest(t, st); len(got) != 1 || got[0] != "a" {
		t.Fatalf("single queue = %v", got)
	}

	// 4 entries including one dangling ID: set is preserved, length unchanged.
	if err := st.SetSetting(store.KeyQueueIDs, `["a","ghost","b","c","d"]`); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runShuffleQueue(st, true, &out, &errOut); code != 0 || out.String() != "Would shuffle 5 queued tracks\n" {
		t.Fatalf("dry-run code=%d out=%q", code, out.String())
	}
	if got := readQueueIDsForTest(t, st); strings.Join(got, ",") != "a,ghost,b,c,d" {
		t.Fatalf("dry-run modified queue: %v", got)
	}
	out.Reset()
	if code := runShuffleQueue(st, false, &out, &errOut); code != 0 || out.String() != "Shuffled 5 queued tracks\n" {
		t.Fatalf("shuffle code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	got := readQueueIDsForTest(t, st)
	if len(got) != 5 {
		t.Fatalf("shuffled len = %d: %v", len(got), got)
	}
	seen := map[string]int{}
	for _, id := range got {
		seen[id]++
	}
	for _, id := range []string{"a", "ghost", "b", "c", "d"} {
		if seen[id] != 1 {
			t.Fatalf("shuffled queue = %v, want each of a,ghost,b,c,d once", got)
		}
	}
}

func TestShuffleIDsWithRandDeterministic(t *testing.T) {
	// intn always 0 swaps each i with index 0: [a,b,c,d] -> [b,c,d,a].
	ids := []string{"a", "b", "c", "d"}
	shuffleIDsWithRand(ids, func(int) int { return 0 })
	if strings.Join(ids, ",") != "b,c,d,a" {
		t.Fatalf("reverse shuffle = %v", ids)
	}
	// intn always returns i -> identity.
	ids = []string{"a", "b", "c", "d"}
	shuffleIDsWithRand(ids, func(n int) int { return n - 1 })
	if strings.Join(ids, ",") != "a,b,c,d" {
		t.Fatalf("identity shuffle = %v", ids)
	}
	// Out-of-range random values fall back to no swap, never panic.
	ids = []string{"a", "b", "c"}
	shuffleIDsWithRand(ids, func(int) int { return 99 })
	if strings.Join(ids, ",") != "a,b,c" {
		t.Fatalf("clamped shuffle = %v", ids)
	}
	// nil intn uses math/rand and preserves the set.
	ids = []string{"a", "b", "c", "d", "e"}
	shuffleIDsWithRand(ids, nil)
	if len(ids) != 5 {
		t.Fatalf("nil rand len = %d", len(ids))
	}
	single := []string{"x"}
	shuffleIDsWithRand(single, func(int) int { t.Fatal("intn called for single element"); return 0 })
}
