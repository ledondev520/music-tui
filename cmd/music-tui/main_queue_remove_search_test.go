package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func queueRemoveSearchStore(t *testing.T) *store.Store {
	t.Helper()
	st, _ := queueRemovePlaylistStore(t)
	// Add a live variant so exclusion and title matching can be exercised.
	live := library.Track{ID: "d", Path: "/m/d.mp3", Title: "Alpha (Live)"}
	if err := st.UpsertTrack(live, 4); err != nil {
		t.Fatal(err)
	}
	if err := saveQueueIDs(st, []string{"a", "b", "c", "d", "ghost"}); err != nil {
		t.Fatal(err)
	}
	return st
}

func TestParseArgsQueueRemoveSearch(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--queue-remove-search", "live"},
		{"--queue-remove-search", "live", "--queue-remove-search", "t:bravo"},
		{"--queue-remove-search", "live", "--queue-remove", "/m/a.mp3"},
		{"--queue-remove-search", "live", "--queue-remove-playlist", "Road"},
		{"--queue-remove-search", "live", "--dry-run"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 {
			t.Fatalf("%v: cli=%+v stderr=%q", args, cli, errOut.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--queue-remove-search") {
		t.Fatal("help missing --queue-remove-search")
	}
	for _, args := range [][]string{
		{"--queue-remove-search"},
		{"--queue-remove-search", ""},
		{"--queue-remove-search", "  "},
		{"--queue-remove-search", "live", "--stats"},
		{"--queue-remove-search", "live", "--queue-prune"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunQueueRemoveSearch(t *testing.T) {
	st := queueRemoveSearchStore(t)
	var out, errOut bytes.Buffer
	if code := runQueueRemoveMixed(st, nil, nil, []string{"live"}, false, &out, &errOut); code != 0 || out.String() != "Removed 1 tracks from the queue\n" {
		t.Fatalf("live: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["a","b","c","ghost"]` {
		t.Fatalf("queue after live = %q", raw)
	}
	// Field prefix and negation share the TUI search semantics.
	out.Reset()
	if code := runQueueRemoveMixed(st, nil, nil, []string{"alpha -live"}, false, &out, &errOut); code != 0 || out.String() != "Removed 1 tracks from the queue\n" {
		t.Fatalf("alpha -live: code=%d out=%q", code, out.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["b","c","ghost"]` {
		t.Fatalf("queue after alpha -live = %q", raw)
	}
	// Multiple queries union with playlist and path removals; the stale ghost
	// entry is not matched by a query but stays until pruned.
	out.Reset()
	if code := runQueueRemoveMixed(st, []string{"Road"}, []string{"/m/b.mp3"}, []string{"t:bravo", "c"}, true, &out, &errOut); code != 0 || out.String() != "Would remove 2 tracks from the queue\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["b","c","ghost"]` {
		t.Fatalf("dry-run wrote queue: %q", raw)
	}
	out.Reset()
	if code := runQueueRemoveMixed(st, []string{"Road"}, []string{"/m/b.mp3"}, []string{"t:bravo", "c"}, false, &out, &errOut); code != 0 || out.String() != "Removed 2 tracks from the queue\n" {
		t.Fatalf("combined: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["ghost"]` {
		t.Fatalf("queue after combined = %q", raw)
	}
	// Unknown playlist still fails the whole removal.
	out.Reset()
	if code := runQueueRemoveMixed(st, []string{"Missing"}, nil, []string{"x"}, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("unknown: code=%d err=%q", code, errOut.String())
	}
}
