package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func queueRemovePlaylistStore(t *testing.T) (*store.Store, []library.Track) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "qrp.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	tracks := []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "Alpha"},
		{ID: "b", Path: "/m/b.mp3", Title: "Bravo"},
		{ID: "c", Path: "/m/c.mp3", Title: "Charlie"},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"b", "c"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	if err := saveQueueIDs(st, []string{"a", "b", "c"}); err != nil {
		t.Fatal(err)
	}
	return st, tracks
}

func TestParseArgsQueueRemovePlaylist(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--queue-remove-playlist", "Road"},
		{"--queue-remove-playlist", "Road", "--queue-remove-playlist", "Other"},
		{"--queue-remove-playlist", "Road", "--queue-remove", "/m/a.mp3"},
		{"--queue-remove-playlist", "Road", "--dry-run"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 {
			t.Fatalf("%v: cli=%+v stderr=%q", args, cli, errOut.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--queue-remove-playlist") {
		t.Fatal("help missing --queue-remove-playlist")
	}
	for _, args := range [][]string{
		{"--queue-remove-playlist"},
		{"--queue-remove-playlist", ""},
		{"--queue-remove-playlist", "  "},
		{"--queue-remove-playlist", "Road", "--stats"},
		{"--queue-remove-playlist", "Road", "--queue-prune"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunQueueRemovePlaylist(t *testing.T) {
	st, _ := queueRemovePlaylistStore(t)
	var out, errOut bytes.Buffer
	// dry-run reports without writing.
	if code := runQueueRemoveMixed(st, []string{"Road"}, nil, nil, true, &out, &errOut); code != 0 || out.String() != "Would remove 2 tracks from the queue\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["a","b","c"]` {
		t.Fatalf("dry-run wrote queue: %q", raw)
	}
	// combined with --queue-remove path: union removed once.
	out.Reset()
	if code := runQueueRemoveMixed(st, []string{"Road"}, []string{"/m/a.mp3", "/m/b.mp3"}, nil, false, &out, &errOut); code != 0 || out.String() != "Removed 3 tracks from the queue\n" {
		t.Fatalf("combined: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != "" && raw != "[]" {
		t.Fatalf("queue after combined = %q", raw)
	}
	// miss prints zero and succeeds.
	out.Reset()
	if code := runQueueRemoveMixed(st, []string{"Road"}, nil, nil, false, &out, &errOut); code != 0 || out.String() != "Removed 0 tracks from the queue\n" {
		t.Fatalf("miss: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	// unknown playlist fails with a readable error.
	out.Reset()
	if code := runQueueRemoveMixed(st, []string{"Missing"}, nil, nil, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("unknown: code=%d err=%q", code, errOut.String())
	}
}
