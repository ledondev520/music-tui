package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func seedListeningStatsStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "listen.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	for _, tr := range []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "Alpha", Artist: "Miles", Duration: 3 * time.Minute},
		{ID: "b", Path: "/m/b.mp3", Title: "Beta", Artist: "Bill", Duration: 2 * time.Minute},
	} {
		if err := st.UpsertTrack(tr, 1); err != nil {
			t.Fatal(err)
		}
	}
	t1 := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC)
	for _, call := range []struct {
		id string
		at time.Time
	}{{"a", t1}, {"a", t1.Add(time.Hour)}, {"b", t2}} {
		if err := st.RecordPlayAt(call.id, call.at); err != nil {
			t.Fatal(err)
		}
	}
	return st
}

func TestParseArgsListeningStats(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--listening-stats"},
		{"--listening-stats-json"},
		{"--listening-stats", "--query", "miles", "--limit", "2"},
		{"--listening-stats-json", "--query", "miles", "--limit", "1"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || (!cli.listeningStats && !cli.listeningStatsJSON) {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--listening-stats", "--stats"},
		{"--listening-stats", "--listening-stats-json"},
		{"--listening-stats", "--query", "miles", "--limit", "0"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunListeningStats(t *testing.T) {
	st := seedListeningStatsStore(t)
	var out, errOut bytes.Buffer
	if code := runListeningStats(st, "", 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	want := strings.Join([]string{
		"Total plays: 3",
		"Total listening time: 0:08:00",
		"Busiest day: 2026-12-30",
		"2026-12-31\t1\t0:02:00",
		"2026-12-30\t2\t0:06:00",
		"Top: Miles\tAlpha\t2",
		"Top: Bill\tBeta\t1",
		"Top artist: Miles\t2",
		"Top artist: Bill\t1",
		"",
	}, "\n")
	if out.String() != want {
		t.Fatalf("stdout =\n%q\nwant\n%q", out.String(), want)
	}
	// Query restricts plays to matching tracks; limit truncates day rows.
	out.Reset()
	if code := runListeningStats(st, "s:miles", 1, &out, &errOut); code != 0 {
		t.Fatalf("filtered code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Total plays: 2") || strings.Contains(out.String(), "2026-12-31\t") || strings.Contains(out.String(), "Bill") {
		t.Fatalf("filtered stdout = %q", out.String())
	}
	// Empty log prints zeros and '-' busiest day.
	empty, err := store.Open(filepath.Join(t.TempDir(), "empty.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = empty.Close() }()
	out.Reset()
	if code := runListeningStats(empty, "", 0, &out, &errOut); code != 0 {
		t.Fatalf("empty code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Total plays: 0") || !strings.Contains(out.String(), "Busiest day: -") {
		t.Fatalf("empty stdout = %q", out.String())
	}
}

func TestRunListeningStatsJSON(t *testing.T) {
	st := seedListeningStatsStore(t)
	var out, errOut bytes.Buffer
	if code := runListeningStatsJSON(st, "", 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	var got listeningStatsResult
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("json = %v\n%s", err, out.String())
	}
	if got.TotalPlays != 3 || got.TotalDurationMs != 8*60*1000 || got.BusiestDay == nil || *got.BusiestDay != "2026-12-30" {
		t.Fatalf("result = %+v", got)
	}
	if len(got.Days) != 2 || got.Days[0].Date != "2026-12-31" || got.Days[1].Plays != 2 || got.Days[1].DurationMs != 6*60*1000 {
		t.Fatalf("days = %+v", got.Days)
	}
	if len(got.TopTracks) != 2 || got.TopTracks[0].ID != "a" || got.TopTracks[0].Plays != 2 {
		t.Fatalf("top = %+v", got.TopTracks)
	}
	// Limit truncates days; top tracks unaffected; empty log yields [] and null.
	out.Reset()
	if code := runListeningStatsJSON(st, "", 1, &out, &errOut); code != 0 {
		t.Fatalf("limit code=%d", code)
	}
	got = listeningStatsResult{}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Days) != 1 || got.Days[0].Date != "2026-12-31" || len(got.TopTracks) != 2 {
		t.Fatalf("limited result = %+v", got)
	}
	empty, err := store.Open(filepath.Join(t.TempDir(), "empty.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = empty.Close() }()
	out.Reset()
	if code := runListeningStatsJSON(empty, "", 0, &out, &errOut); code != 0 {
		t.Fatalf("empty code=%d", code)
	}
	if !strings.Contains(out.String(), `"days": []`) || !strings.Contains(out.String(), `"busiest_day": null`) || !strings.Contains(out.String(), `"top_artists": []`) {
		t.Fatalf("empty json = %s", out.String())
	}
}
