package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func queueIDsOf(t *testing.T, st *store.Store) string {
	t.Helper()
	raw, err := st.GetSetting(store.KeyQueueIDs)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join(parseQueueIDs(raw), ",")
}

func TestParseArgsQueueNext(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--queue-next", "/m/a.mp3", "--queue-next", "/m/b.mp3"}, &out, &errOut)
	if !cli.run || cli.code != 0 || len(cli.queueNextPaths) != 2 {
		t.Fatalf("cli = %+v stderr=%q", cli, errOut.String())
	}
	cli = parseArgsFull([]string{"--import-queue-next", "/tmp/q.m3u", "--dry-run"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.importQueueNext != "/tmp/q.m3u" || !cli.dryRun {
		t.Fatalf("import cli = %+v stderr=%q", cli, errOut.String())
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--queue-next") || !strings.Contains(out.String(), "--import-queue-next") {
		t.Fatalf("help missing queue-next flags")
	}
	for _, args := range [][]string{
		{"--import-queue-next", ""},
		{"--import-queue-next", " "},
		{"--queue-next", "/m/a.mp3", "--stats"},
		{"--queue-next", "/m/a.mp3", "--queue", "/m/b.mp3"},
		{"--queue-next", "/m/a.mp3", "--import-queue-next", "/tmp/q.m3u"},
		{"--import-queue-next", "/tmp/q.m3u", "--clear-queue"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunQueueNext(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	if err := saveQueueIDs(st, []string{"c"}); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runQueueNext(st, []string{"/m/a.mp3", "/m/b.mp3"}, true, &out, &errOut); code != 0 {
		t.Fatalf("dry-run code = %d stderr=%q", code, errOut.String())
	}
	if out.String() != "Would queue 2 tracks\n" || queueIDsOf(t, st) != "c" {
		t.Fatalf("dry-run out=%q queue=%s", out.String(), queueIDsOf(t, st))
	}
	out.Reset()
	if code := runQueueNext(st, []string{"/m/a.mp3", "/m/b.mp3"}, false, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr=%q", code, errOut.String())
	}
	if out.String() != "Queued 2 tracks\n" || queueIDsOf(t, st) != "a,b,c" {
		t.Fatalf("out=%q queue=%s", out.String(), queueIDsOf(t, st))
	}
	// Already-queued IDs are skipped, keeping the rest in parameter order.
	out.Reset()
	if code := runQueueNext(st, []string{"/m/a.mp3", "/m/b.mp3"}, false, &out, &errOut); code != 0 || out.String() != "Queued 0 tracks\n" {
		t.Fatalf("repeat code=%d out=%q", code, out.String())
	}
	if queueIDsOf(t, st) != "a,b,c" {
		t.Fatalf("queue after repeat = %s", queueIDsOf(t, st))
	}
	// Unknown path fails without writing.
	out.Reset()
	errOut.Reset()
	if code := runQueueNext(st, []string{"/m/a.mp3", "/m/missing.mp3"}, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("unknown code=%d stderr=%q", code, errOut.String())
	}
	if queueIDsOf(t, st) != "a,b,c" {
		t.Fatalf("queue after unknown = %s", queueIDsOf(t, st))
	}
	// Duplicate paths in one call collapse to a single entry.
	if err := saveQueueIDs(st, nil); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runQueueNext(st, []string{"/m/a.mp3", "/m/a.mp3"}, false, &out, &errOut); code != 0 || out.String() != "Queued 1 tracks\n" {
		t.Fatalf("dup code=%d out=%q", code, out.String())
	}
	if queueIDsOf(t, st) != "a" {
		t.Fatalf("queue after dup = %s", queueIDsOf(t, st))
	}
}

func TestRunImportQueueNext(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	if err := saveQueueIDs(st, []string{"a", "c"}); err != nil {
		t.Fatal(err)
	}
	m3u := filepath.Join(t.TempDir(), "q.m3u")
	content := "#EXTM3U\n/m/b.mp3\n/m/unknown.mp3\n/m/c.mp3\n"
	if err := os.WriteFile(m3u, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runImportQueueNext(st, m3u, true, &out, &errOut); code != 0 {
		t.Fatalf("dry-run code = %d stderr=%q", code, errOut.String())
	}
	if out.String() != "Would queue 1 tracks\n" || queueIDsOf(t, st) != "a,c" {
		t.Fatalf("dry-run out=%q queue=%s", out.String(), queueIDsOf(t, st))
	}
	out.Reset()
	if code := runImportQueueNext(st, m3u, false, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr=%q", code, errOut.String())
	}
	if out.String() != "Queued 1 tracks\n" || queueIDsOf(t, st) != "b,a,c" {
		t.Fatalf("out=%q queue=%s", out.String(), queueIDsOf(t, st))
	}
	// Missing M3U fails with exit 1.
	out.Reset()
	errOut.Reset()
	if code := runImportQueueNext(st, filepath.Join(t.TempDir(), "nope.m3u"), false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing m3u code=%d stderr=%q", code, errOut.String())
	}
}

func TestDryRunQueueEnqueueModes(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	if err := saveQueueIDs(st, []string{"a"}); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runQueueTracks(st, []string{"/m/a.mp3", "/m/b.mp3"}, true, &out, &errOut); code != 0 || out.String() != "Would queue 1 tracks\n" {
		t.Fatalf("queue dry-run code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if queueIDsOf(t, st) != "a" {
		t.Fatalf("queue changed: %s", queueIDsOf(t, st))
	}
	m3u := filepath.Join(t.TempDir(), "q.m3u")
	if err := os.WriteFile(m3u, []byte("/m/b.mp3\n/m/c.mp3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runImportQueue(st, m3u, true, &out, &errOut); code != 0 || out.String() != "Would queue 2 tracks\n" {
		t.Fatalf("import dry-run code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := runSearchTracks(st, "s:Y", true, true, "", 0, &out, &errOut); code != 0 || out.String() != "Would queue 1 tracks\n" {
		t.Fatalf("search dry-run code=%d out=%q", code, out.String())
	}
	if queueIDsOf(t, st) != "a" {
		t.Fatalf("queue changed by dry-runs: %s", queueIDsOf(t, st))
	}
	// Errors still exit 1 in dry-run.
	out.Reset()
	errOut.Reset()
	if code := runQueueTracks(st, []string{"/m/missing.mp3"}, true, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("unknown dry-run code=%d stderr=%q", code, errOut.String())
	}
	if code := runImportQueue(st, filepath.Join(t.TempDir(), "nope.m3u"), true, &out, &errOut); code != 1 {
		t.Fatalf("missing m3u dry-run code=%d", code)
	}
}

func TestParseArgsDryRunQueueEnqueueModes(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--queue", "/m/a.mp3", "--dry-run"},
		{"--import-queue", "/tmp/q.m3u", "--dry-run"},
		{"--search-queue", "x", "--dry-run"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || !cli.dryRun {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--search", "x", "--dry-run"},
		{"--queue-tracks", "--dry-run"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}
