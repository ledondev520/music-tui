package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestParseArgsRemoveHistory(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--remove-history", "/m/a.mp3", "--remove-history", "/m/b.mp3", "--dry-run"}, &out, &errOut)
	if !cli.run || cli.code != 0 || len(cli.historyRemove) != 2 || !cli.dryRun {
		t.Fatalf("cli = %+v", cli)
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--remove-history") {
		t.Fatalf("help missing --remove-history")
	}
	for _, args := range [][]string{
		{"--remove-history", ""},
		{"--remove-history", " "},
		{"--remove-history", "/m/a.mp3", "--clear-history"},
		{"--remove-history", "/m/a.mp3", "--stats-json"},
		{"--remove-history", "/m/a.mp3", "--dedupe-queue"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunRemoveHistory(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i, id := range []string{"a", "b", "c"} {
		if err := st.RecordPlayAt(id, base.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	if code := runRemoveHistory(st, []string{"/m/a.mp3", "/m/unknown.mp3"}, nil, nil, true, &out, &errOut); code != 0 {
		t.Fatalf("dry-run code = %d stderr=%q", code, errOut.String())
	}
	if out.String() != "Would remove 1 history entries\n" {
		t.Fatalf("dry-run stdout = %q", out.String())
	}
	if n, _ := st.HistoryCount(); n != 3 {
		t.Fatalf("dry-run changed history: %d", n)
	}
	out.Reset()
	if code := runRemoveHistory(st, []string{"/m/a.mp3", "/m/unknown.mp3"}, nil, nil, false, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr=%q", code, errOut.String())
	}
	if out.String() != "Removed 1 history entries\n" {
		t.Fatalf("stdout = %q", out.String())
	}
	entries, err := st.RecentTrackEntries(0)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Track.ID != "c" || entries[1].Track.ID != "b" {
		t.Fatalf("history after remove = %+v", entries)
	}
	// Cumulative stats are untouched.
	stats, err := st.TrackPlayStats("a")
	if err != nil || stats.PlayCount != 1 {
		t.Fatalf("stats for a = %+v err=%v", stats, err)
	}
	// Removing an entry not in the history prints 0.
	out.Reset()
	if code := runRemoveHistory(st, []string{"/m/a.mp3"}, nil, nil, false, &out, &errOut); code != 0 || out.String() != "Removed 0 history entries\n" {
		t.Fatalf("repeat code=%d out=%q", code, out.String())
	}
}
