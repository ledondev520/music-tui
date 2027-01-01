package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestParseArgsRemovePlayLog(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--remove-play-log", "/m/a.mp3", "--remove-play-log", "/m/b.mp3", "--dry-run"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.dryRun || len(cli.playLogRemove) != 2 || cli.playLogRemove[0] != "/m/a.mp3" {
		t.Fatalf("cli = %+v stderr=%q", cli, errOut.String())
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--remove-play-log") {
		t.Fatal("help missing --remove-play-log")
	}
	for _, args := range [][]string{
		{"--remove-play-log"},
		{"--remove-play-log", ""},
		{"--remove-play-log", " "},
		{"--remove-play-log", "/m/a.mp3", "--clear-play-log"},
		{"--remove-play-log", "/m/a.mp3", "--stats-json"},
		{"--remove-play-log", "/m/a.mp3", "--dedupe-queue"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got code=%d stderr=%q", args, got.code, e.String())
		}
	}
}

func TestRunRemovePlayLog(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i, id := range []string{"a", "a", "b"} {
		if err := st.RecordPlayAt(id, base.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	beforeHistory, _ := st.HistoryCount()
	var out, errOut bytes.Buffer
	if code := runRemovePlayLog(st, []string{"/m/a.mp3", "/m/a.mp3", "/m/unknown.mp3"}, nil, nil, true, &out, &errOut); code != 0 {
		t.Fatalf("dry-run code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Would remove 2 play-log entries\n" {
		t.Fatalf("dry-run stdout = %q", out.String())
	}
	if n, _ := st.PlayLogCount(); n != 3 {
		t.Fatalf("dry-run changed play log: %d", n)
	}
	out.Reset()
	if code := runRemovePlayLog(st, []string{"/m/a.mp3", "/m/a.mp3", "/m/unknown.mp3"}, nil, nil, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Removed 2 play-log entries\n" {
		t.Fatalf("stdout = %q", out.String())
	}
	rows, err := st.PlayLogRows()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].TrackID != "b" {
		t.Fatalf("play log after remove = %+v", rows)
	}
	if n, _ := st.HistoryCount(); n != beforeHistory {
		t.Fatalf("history changed: %d -> %d", beforeHistory, n)
	}
	if stat, _ := st.TrackPlayStats("a"); stat.PlayCount != 2 {
		t.Fatalf("a stats after remove = %+v, want 2 plays", stat)
	}
	out.Reset()
	if code := runRemovePlayLog(st, []string{"/m/a.mp3"}, nil, nil, false, &out, &errOut); code != 0 || out.String() != "Removed 0 play-log entries\n" {
		t.Fatalf("repeat code=%d out=%q", code, out.String())
	}
}
