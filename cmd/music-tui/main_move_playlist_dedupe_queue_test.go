package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func seedThreePlaylists(t *testing.T) *store.Store {
	t.Helper()
	st, road := seedPlaylistCLIStore(t)
	if err := st.RenamePlaylist(road.ID, "A"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreatePlaylist("B"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreatePlaylist("C"); err != nil {
		t.Fatal(err)
	}
	return st
}

func playlistNamesOf(t *testing.T, st *store.Store) []string {
	t.Helper()
	pls, err := st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(pls))
	for _, pl := range pls {
		names = append(names, pl.Name)
	}
	return names
}

func TestParseArgsMovePlaylist(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--move-playlist", "C", "--to-position", "0"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.movePlaylist != "C" || cli.toPosition != 0 || !cli.toPositionSet {
		t.Fatalf("cli = %+v", cli)
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--move-playlist") || !strings.Contains(out.String(), "--to-position") {
		t.Fatalf("help missing move-playlist flags")
	}
	for _, args := range [][]string{
		{"--move-playlist", "C"},
		{"--move-playlist", ""},
		{"--move-playlist", "C", "--to-position", "-1"},
		{"--move-playlist", "C", "--to-position", "1", "--stats"},
		{"--move-playlist", "C", "--to-position", "1", "--dedupe-queue"},
		{"--to-position", "1"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunMovePlaylist(t *testing.T) {
	st := seedThreePlaylists(t)
	var out, errOut bytes.Buffer
	if code := runMovePlaylist(st, "C", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr=%q", code, errOut.String())
	}
	if out.String() != "Moved C to position 1\n" {
		t.Fatalf("stdout = %q", out.String())
	}
	if got := strings.Join(playlistNamesOf(t, st), ","); got != "C,A,B" {
		t.Fatalf("order = %s", got)
	}
	// Clamp to the end with dry-run, leaving order unchanged.
	out.Reset()
	if code := runMovePlaylist(st, "A", 99, true, &out, &errOut); code != 0 {
		t.Fatalf("dry-run code = %d stderr=%q", code, errOut.String())
	}
	if out.String() != "Would move A to position 3\n" {
		t.Fatalf("dry-run stdout = %q", out.String())
	}
	if got := strings.Join(playlistNamesOf(t, st), ","); got != "C,A,B" {
		t.Fatalf("order changed by dry-run: %s", got)
	}
	// Favorites and unknown names fail without changing order.
	for _, name := range []string{"favorites", "Nope"} {
		out.Reset()
		errOut.Reset()
		if code := runMovePlaylist(st, name, 0, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
			t.Fatalf("%s: code=%d stderr=%q", name, code, errOut.String())
		}
	}
	if got := strings.Join(playlistNamesOf(t, st), ","); got != "C,A,B" {
		t.Fatalf("order after errors = %s", got)
	}
	// Real clamped move to the end.
	out.Reset()
	if code := runMovePlaylist(st, "C", 99, false, &out, &errOut); code != 0 {
		t.Fatalf("end move code = %d", code)
	}
	if out.String() != "Moved C to position 3\n" || strings.Join(playlistNamesOf(t, st), ",") != "A,B,C" {
		t.Fatalf("end move out=%q order=%v", out.String(), playlistNamesOf(t, st))
	}
}

func TestParseArgsDedupeQueue(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--dedupe-queue"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.dedupeQueue {
		t.Fatalf("cli = %+v", cli)
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--dedupe-queue") {
		t.Fatalf("help missing --dedupe-queue")
	}
	for _, args := range [][]string{
		{"--dedupe-queue", "--clear-queue"},
		{"--dedupe-queue", "--stats-json"},
		{"--dedupe-queue", "--move-playlist", "A", "--to-position", "0"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunDedupeQueue(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	if err := saveQueueIDs(st, []string{"a", "b", "a", "ghost", "b", "ghost"}); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runDedupeQueue(st, true, &out, &errOut); code != 0 {
		t.Fatalf("dry-run code = %d stderr=%q", code, errOut.String())
	}
	if out.String() != "Would remove 3 duplicate tracks from the queue\n" {
		t.Fatalf("dry-run stdout = %q", out.String())
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); len(parseQueueIDs(raw)) != 6 {
		t.Fatalf("dry-run changed queue: %s", raw)
	}
	out.Reset()
	if code := runDedupeQueue(st, false, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr=%q", code, errOut.String())
	}
	if out.String() != "Removed 3 duplicate tracks from the queue\n" {
		t.Fatalf("stdout = %q", out.String())
	}
	raw, _ := st.GetSetting(store.KeyQueueIDs)
	if got := strings.Join(parseQueueIDs(raw), ","); got != "a,b,ghost" {
		t.Fatalf("queue = %s", got)
	}
	// Running again is a zero-removal no-op.
	out.Reset()
	if code := runDedupeQueue(st, false, &out, &errOut); code != 0 || out.String() != "Removed 0 duplicate tracks from the queue\n" {
		t.Fatalf("repeat code=%d out=%q", code, out.String())
	}
	// Empty queue prints 0.
	if err := saveQueueIDs(st, nil); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runDedupeQueue(st, false, &out, &errOut); code != 0 || out.String() != "Removed 0 duplicate tracks from the queue\n" {
		t.Fatalf("empty code=%d out=%q", code, out.String())
	}
}
