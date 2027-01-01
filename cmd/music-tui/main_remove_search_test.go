package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func removeSearchStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "rs.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	dir := t.TempDir()
	for i, spec := range []struct{ id, title, genre string }{
		{"a", "Alpha", "Jazz"},
		{"b", "Bravo", "Jazz"},
		{"c", "Charlie", "Rock"},
	} {
		p := filepath.Join(dir, spec.id+".mp3")
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := st.UpsertTrack(library.Track{ID: spec.id, Path: p, Title: spec.title, Genre: spec.genre}, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i, id := range []string{"a", "b", "a", "c", "b"} {
		if err := st.RecordPlayAt(id, base.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	return st
}

func TestParseArgsRemoveSearch(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, tc := range []struct {
		args []string
		ok   func(cliArgs) bool
	}{
		{[]string{"--remove-history-search", "g:Jazz", "--dry-run"}, func(c cliArgs) bool { return len(c.historyRemoveSearch) == 1 && c.dryRun }},
		{[]string{"--remove-stats-search", "a", "--remove-stats-search", "b"}, func(c cliArgs) bool { return len(c.statsRemoveSearch) == 2 }},
		{[]string{"--remove-play-log-search", "t:Alpha", "--remove-play-log", "/m/b.mp3"}, func(c cliArgs) bool { return len(c.playLogRemoveSearch) == 1 && len(c.playLogRemove) == 1 }},
	} {
		cli := parseArgsFull(tc.args, &out, &errOut)
		if !cli.run || cli.code != 0 || !tc.ok(cli) {
			t.Fatalf("%v: cli=%+v stderr=%q", tc.args, cli, errOut.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, flag := range []string{"--remove-history-search", "--remove-stats-search", "--remove-play-log-search"} {
		if !strings.Contains(out.String(), flag) {
			t.Fatalf("help missing %s", flag)
		}
	}
	for _, args := range [][]string{
		{"--remove-history-search"},
		{"--remove-history-search", ""},
		{"--remove-stats-search", " "},
		{"--remove-play-log-search", ""},
		{"--remove-history-search", "x", "--stats-json"},
		{"--remove-stats-search", "x", "--clear-history"},
		{"--remove-play-log-search", "x", "--clear-stats"},
		{"--remove-history-search", "x", "--remove-stats-search", "y"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunRemoveHistorySearch(t *testing.T) {
	st := removeSearchStore(t)
	var out, errOut bytes.Buffer
	if code := runRemoveHistory(st, nil, []string{"g:Jazz"}, nil, true, &out, &errOut); code != 0 || out.String() != "Would remove 2 history entries\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if n, _ := st.HistoryCount(); n != 3 {
		t.Fatalf("dry changed history: %d", n)
	}
	out.Reset()
	if code := runRemoveHistory(st, nil, []string{"g:Jazz"}, nil, false, &out, &errOut); code != 0 || out.String() != "Removed 2 history entries\n" {
		t.Fatalf("remove: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	entries, err := st.RecentTrackEntries(0)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Track.ID == "a" || e.Track.ID == "b" {
			t.Fatalf("query-matched track left in history: %s", e.Track.ID)
		}
	}
	if len(entries) != 1 || entries[0].Track.ID != "c" {
		t.Fatalf("history after remove = %+v", entries)
	}
	// Combined path + query union: query matches Rock (c), path removes a.
	out.Reset()
	if code := runRemoveHistory(st, []string{"/nonexistent.mp3"}, []string{"g:Rock"}, nil, false, &out, &errOut); code != 0 || out.String() != "Removed 1 history entries\n" {
		t.Fatalf("combined: code=%d out=%q", code, out.String())
	}
	// Negation query excludes matched term.
	out.Reset()
	if code := runRemoveHistory(st, nil, []string{"g:Jazz -t:Alpha"}, nil, true, &out, &errOut); code != 0 || out.String() != "Would remove 0 history entries\n" {
		t.Fatalf("negation: code=%d out=%q", code, out.String())
	}
}

func TestRunRemoveStatsSearch(t *testing.T) {
	st := removeSearchStore(t)
	var out, errOut bytes.Buffer
	if code := runRemoveStats(st, nil, []string{"t:Bravo"}, nil, true, &out, &errOut); code != 0 || out.String() != "Would remove 1 play stats\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if stat, _ := st.TrackPlayStats("b"); stat.PlayCount == 0 {
		t.Fatal("dry changed stats")
	}
	out.Reset()
	if code := runRemoveStats(st, nil, []string{"g:Jazz"}, nil, false, &out, &errOut); code != 0 || out.String() != "Removed 2 play stats\n" {
		t.Fatalf("remove: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if stat, _ := st.TrackPlayStats("a"); stat.PlayCount != 0 {
		t.Fatalf("a stats = %+v", stat)
	}
	if stat, _ := st.TrackPlayStats("c"); stat.PlayCount == 0 {
		t.Fatalf("c stats removed unexpectedly: %+v", stat)
	}
	// Query with no stats prints 0.
	out.Reset()
	if code := runRemoveStats(st, nil, []string{"g:Jazz"}, nil, false, &out, &errOut); code != 0 || out.String() != "Removed 0 play stats\n" {
		t.Fatalf("repeat: code=%d out=%q", code, out.String())
	}
}

func TestRunRemovePlayLogSearch(t *testing.T) {
	st := removeSearchStore(t)
	var out, errOut bytes.Buffer
	// Play log has 3 rows for a/b (a twice, b twice actually 4 rows total).
	if code := runRemovePlayLog(st, nil, []string{"g:Jazz"}, nil, true, &out, &errOut); code != 0 || out.String() != "Would remove 4 play-log entries\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if n, _ := st.PlayLogCount(); n != 5 {
		t.Fatalf("dry changed play log: %d", n)
	}
	out.Reset()
	if code := runRemovePlayLog(st, nil, []string{"t:Charlie"}, nil, false, &out, &errOut); code != 0 || out.String() != "Removed 1 play-log entries\n" {
		t.Fatalf("charles: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	// Combined: query Jazz plus path for c (already gone) counts remaining 4.
	if code := runRemovePlayLog(st, []string{"/m/c.mp3"}, []string{"g:Jazz", "g:Rock"}, nil, false, &out, &errOut); code != 0 || out.String() != "Removed 4 play-log entries\n" {
		t.Fatalf("combined: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if n, _ := st.PlayLogCount(); n != 0 {
		t.Fatalf("play log not empty: %d", n)
	}
}
