package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestParseArgsRemoveStats(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--remove-stats", "/m/a.mp3", "--remove-stats", "/m/b.mp3", "--dry-run"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.dryRun || len(cli.statsRemove) != 2 || cli.statsRemove[0] != "/m/a.mp3" {
		t.Fatalf("cli = %+v stderr=%q", cli, errOut.String())
	}
	help := parseArgsFull([]string{"--help"}, &out, &errOut)
	if help.code != 0 || !strings.Contains(out.String(), "--remove-stats") {
		t.Fatalf("help missing --remove-stats")
	}
	for _, args := range [][]string{
		{"--remove-stats"},
		{"--remove-stats", ""},
		{"--remove-stats", " "},
		{"--remove-stats", "/m/a.mp3", "--clear-stats"},
		{"--remove-stats", "/m/a.mp3", "--stats-json"},
		{"--remove-stats", "/m/a.mp3", "--dedupe-queue"},
	} {
		var o, e bytes.Buffer
		if got := parseArgsFull(args, &o, &e); got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: code=%d stderr=%q", args, got.code, e.String())
		}
	}
}

func TestRunRemoveStats(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, id := range []string{"a", "a", "b"} {
		if err := st.RecordPlayAt(id, base); err != nil {
			t.Fatal(err)
		}
	}
	beforeHistory, _ := st.HistoryCount()
	var out, errOut bytes.Buffer
	if code := runRemoveStats(st, []string{"/m/a.mp3", "/m/unknown.mp3"}, nil, nil, true, &out, &errOut); code != 0 {
		t.Fatalf("dry-run code = %d stderr=%q", code, errOut.String())
	}
	if out.String() != "Would remove 1 play stats\n" {
		t.Fatalf("dry-run stdout = %q", out.String())
	}
	if stat, _ := st.TrackPlayStats("a"); stat.PlayCount != 2 {
		t.Fatalf("dry-run changed stats: %+v", stat)
	}
	out.Reset()
	if code := runRemoveStats(st, []string{"/m/a.mp3", "/m/a.mp3", "/m/unknown.mp3"}, nil, nil, false, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr=%q", code, errOut.String())
	}
	if out.String() != "Removed 1 play stats\n" {
		t.Fatalf("stdout = %q", out.String())
	}
	if stat, _ := st.TrackPlayStats("a"); stat.PlayCount != 0 {
		t.Fatalf("a stats after remove = %+v", stat)
	}
	if stat, _ := st.TrackPlayStats("b"); stat.PlayCount != 1 {
		t.Fatalf("b stats after remove = %+v, want 1", stat)
	}
	if after, _ := st.HistoryCount(); after != beforeHistory {
		t.Fatalf("history changed: %d -> %d", beforeHistory, after)
	}
	out.Reset()
	if code := runRemoveStats(st, []string{"/m/a.mp3"}, nil, nil, false, &out, &errOut); code != 0 || out.String() != "Removed 0 play stats\n" {
		t.Fatalf("repeat code=%d out=%q", code, out.String())
	}
}
