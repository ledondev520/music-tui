package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestParseArgsClearPlayLog(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{{"--clear-play-log"}, {"--clear-play-log", "--dry-run"}} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || !cli.clearPlayLog {
			t.Fatalf("%v: cli=%+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--clear-play-log", "--clear-history"},
		{"--clear-play-log", "--clear-stats"},
		{"--clear-play-log", "--stats"},
		{"--clear-play-log", "--listening-stats"},
	} {
		var o, e bytes.Buffer
		if got := parseArgsFull(args, &o, &e); got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got code=%d stderr=%q", args, got.code, e.String())
		}
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--clear-play-log") {
		t.Fatal("help missing --clear-play-log")
	}
}
func TestRunClearPlayLog(t *testing.T) {
	st := seedListeningStatsStore(t)
	var out, errOut bytes.Buffer
	if code := runClearPlayLog(st, true, &out, &errOut); code != 0 || out.String() != "Would clear 3 play-log entries\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runClearPlayLog(st, false, &out, &errOut); code != 0 || out.String() != "Cleared 3 play-log entries\n" {
		t.Fatalf("clear: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	// Play log is empty but history and cumulative stats survive.
	out.Reset()
	if code := runListeningStatsJSON(st, "", 0, &out, &errOut); code != 0 {
		t.Fatalf("json code=%d", code)
	}
	var got listeningStatsResult
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.TotalPlays != 0 || got.BusiestDay != nil || len(got.Days) != 0 || len(got.TopTracks) != 0 {
		t.Fatalf("stats after clear = %+v", got)
	}
	if n, err := st.HistoryCount(); err != nil || n != 2 {
		t.Fatalf("history count = %d err=%v, want 2", n, err)
	}
	stats, err := st.TrackPlayStats("a")
	if err != nil || stats.PlayCount != 2 {
		t.Fatalf("track stats a = %+v err=%v, want 2 plays", stats, err)
	}
	out.Reset()
	if code := runClearPlayLog(st, false, &out, &errOut); code != 0 || out.String() != "Cleared 0 play-log entries\n" {
		t.Fatalf("second clear: code=%d out=%q", code, out.String())
	}
}
