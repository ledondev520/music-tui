package main

import (
	"bytes"
	"encoding/json"
	"os"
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
		{ID: "a", Path: "/m/a.mp3", Title: "Alpha", Artist: "Miles", Album: "Kind", Duration: 3 * time.Minute},
		{ID: "b", Path: "/m/b.mp3", Title: "Beta", Artist: "Bill", Album: "Portrait", Duration: 2 * time.Minute},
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
	if code := runListeningStats(st, "", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	want := strings.Join([]string{
		"Total plays: 3",
		"Total listening time: 0:08:00",
		"Busiest day: 2026-12-30",
		"Current streak: 0 days",
		"Longest streak: 2 days",
		"2026-12-31\t1\t0:02:00",
		"2026-12-30\t2\t0:06:00",
		"Weekday: Wed\t2\t0:06:00",
		"Weekday: Thu\t1\t0:02:00",
		"Top: Miles\tAlpha\t2",
		"Top: Bill\tBeta\t1",
		"Top artist: Miles\t2",
		"Top artist: Bill\t1",
		"Top album: Kind\tMiles\t2",
		"Top album: Portrait\tBill\t1",
		"",
	}, "\n")
	if out.String() != want {
		t.Fatalf("stdout =\n%q\nwant\n%q", out.String(), want)
	}
	// Query restricts plays to matching tracks; limit truncates day rows.
	out.Reset()
	if code := runListeningStats(st, "s:miles", 1, 0, &out, &errOut); code != 0 {
		t.Fatalf("filtered code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Total plays: 2") || strings.Contains(out.String(), "2026-12-31\t") || strings.Contains(out.String(), "Bill") || strings.Contains(out.String(), "Weekday: Thu") || !strings.Contains(out.String(), "Weekday: Wed\t2") {
		t.Fatalf("filtered stdout = %q", out.String())
	}
	// Empty log prints zeros and '-' busiest day.
	empty, err := store.Open(filepath.Join(t.TempDir(), "empty.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = empty.Close() }()
	out.Reset()
	if code := runListeningStats(empty, "", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("empty code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Total plays: 0") || !strings.Contains(out.String(), "Busiest day: -") || !strings.Contains(out.String(), "Current streak: 0 days") || !strings.Contains(out.String(), "Longest streak: 0 days") {
		t.Fatalf("empty stdout = %q", out.String())
	}
}

func TestRunListeningStatsJSON(t *testing.T) {
	st := seedListeningStatsStore(t)
	var out, errOut bytes.Buffer
	if code := runListeningStatsJSON(st, "", 0, 0, &out, &errOut); code != 0 {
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
	if len(got.TopAlbums) != 2 || got.TopAlbums[0].Album != "Kind" || got.TopAlbums[0].Artist != "Miles" || got.TopAlbums[0].Plays != 2 {
		t.Fatalf("top albums = %+v", got.TopAlbums)
	}
	if len(got.Weekdays) != 7 || got.Weekdays[0].Weekday != "Mon" || got.Weekdays[2].Weekday != "Wed" || got.Weekdays[2].Plays != 2 || got.Weekdays[2].DurationMs != 6*60*1000 || got.Weekdays[3].Plays != 1 {
		t.Fatalf("weekdays = %+v", got.Weekdays)
	}
	if got.CurrentStreak != 0 || got.LongestStreak != 2 {
		t.Fatalf("streaks = %d/%d, want 0/2", got.CurrentStreak, got.LongestStreak)
	}
	// Limit truncates days; top tracks unaffected; empty log yields [] and null.
	out.Reset()
	if code := runListeningStatsJSON(st, "", 1, 0, &out, &errOut); code != 0 {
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
	if code := runListeningStatsJSON(empty, "", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("empty code=%d", code)
	}
	if !strings.Contains(out.String(), `"days": []`) || !strings.Contains(out.String(), `"busiest_day": null`) || !strings.Contains(out.String(), `"top_artists": []`) || !strings.Contains(out.String(), `"top_albums": []`) || !strings.Contains(out.String(), `"current_streak": 0`) || !strings.Contains(out.String(), `"longest_streak": 0`) || !strings.Contains(out.String(), `"weekdays": [`) || !strings.Contains(out.String(), `"weekday": "Sun"`) {
		t.Fatalf("empty json = %s", out.String())
	}
}

func TestParseArgsListeningStatsExport(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--listening-stats", "--listening-stats-export", "/tmp/listen.m3u"},
		{"--listening-stats-json", "--listening-stats-export", "/tmp/listen.m3u"},
		{"--listening-stats", "--listening-stats-export", "/tmp/listen.m3u", "--dry-run"},
		{"--listening-stats", "--listening-stats-export", "/tmp/listen.m3u", "--absolute"},
		{"--listening-stats", "--query", "miles", "--listening-stats-export", "/tmp/listen.m3u"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || cli.listeningStatsExport != "/tmp/listen.m3u" {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--listening-stats-export", "/tmp/listen.m3u"},
		{"--listening-stats", "--listening-stats-export"},
		{"--listening-stats", "--listening-stats-export", "  "},
		{"--listening-stats-export", "/tmp/listen.m3u", "--stats"},
		{"--stats", "--listening-stats-export", "/tmp/listen.m3u"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--listening-stats-export") {
		t.Fatal("help missing --listening-stats-export")
	}
}

func TestRunListeningStatsExport(t *testing.T) {
	st := seedListeningStatsStore(t)
	dir := t.TempDir()
	outPath := filepath.Join(dir, "listen.m3u")
	var out, errOut bytes.Buffer
	if code := runListeningStatsExport(st, outPath, "", 0, false, true, &out, &errOut); code != 0 || out.String() != "Would export 2 tracks to "+outPath+"\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if _, err := os.Stat(outPath); !os.IsNotExist(err) {
		t.Fatalf("dry-run created file: %v", err)
	}
	out.Reset()
	if code := runListeningStatsExport(st, outPath, "", 0, false, false, &out, &errOut); code != 0 || out.String() != "Exported 2 tracks to "+outPath+"\n" {
		t.Fatalf("export: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	want := "#EXTM3U\n#EXTINF:180,Miles - Alpha\n/m/a.mp3\n#EXTINF:120,Bill - Beta\n/m/b.mp3\n"
	if string(data) != want {
		t.Fatalf("m3u = %q, want %q", string(data), want)
	}
	// Query filter restricts the exported tracks.
	out.Reset()
	filtered := filepath.Join(dir, "miles.m3u")
	if code := runListeningStatsExport(st, filtered, "s:bill", 0, false, false, &out, &errOut); code != 0 || out.String() != "Exported 1 tracks to "+filtered+"\n" {
		t.Fatalf("filtered: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if data, _ := os.ReadFile(filtered); strings.Contains(string(data), "/m/a.mp3") || !strings.Contains(string(data), "/m/b.mp3") {
		t.Fatalf("filtered m3u = %q", string(data))
	}
	// Empty log previews zero tracks and writes a header-only file.
	empty, err := store.Open(filepath.Join(t.TempDir(), "empty.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = empty.Close() }()
	out.Reset()
	emptyPath := filepath.Join(dir, "empty.m3u")
	if code := runListeningStatsExport(empty, emptyPath, "", 0, false, false, &out, &errOut); code != 0 || out.String() != "Exported 0 tracks to "+emptyPath+"\n" {
		t.Fatalf("empty: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if data, _ := os.ReadFile(emptyPath); string(data) != "#EXTM3U\n" {
		t.Fatalf("empty m3u = %q", string(data))
	}
}

func TestParseArgsListeningStatsDays(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, tc := range []struct {
		args []string
		days int
	}{
		{[]string{"--listening-stats", "--listening-stats-days", "7"}, 7},
		{[]string{"--listening-stats-json", "--listening-stats-days", "1"}, 1},
		{[]string{"--listening-stats", "--listening-stats-days", "30", "--query", "miles"}, 30},
		{[]string{"--listening-stats", "--listening-stats-days", "14", "--listening-stats-export", "/tmp/w.m3u", "--dry-run"}, 14},
	} {
		cli := parseArgsFull(tc.args, &out, &errOut)
		if !cli.run || cli.code != 0 || cli.listeningStatsDays != tc.days {
			t.Fatalf("%v: cli = %+v stderr=%q", tc.args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--listening-stats-days", "7"},
		{"--listening-stats", "--listening-stats-days", "0"},
		{"--listening-stats", "--listening-stats-days", "-1"},
		{"--listening-stats", "--listening-stats-days", "abc"},
		{"--listening-stats", "--listening-stats-days"},
		{"--listening-stats-days", "7", "--stats"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--listening-stats-days") {
		t.Fatal("help missing --listening-stats-days")
	}
}

func TestRunListeningStatsDaysWindow(t *testing.T) {
	st := seedListeningStatsStore(t)
	// Pin the clock so "today" is 2026-12-31 UTC: the seeded plays are on
	// 2026-12-30 (two of Alpha) and 2026-12-31 (one of Beta).
	oldClock := listeningStatsClock
	listeningStatsClock = func() time.Time { return time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC) }
	t.Cleanup(func() { listeningStatsClock = oldClock })

	var out, errOut bytes.Buffer
	if code := runListeningStats(st, "", 0, 1, &out, &errOut); code != 0 {
		t.Fatalf("days=1 code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Total plays: 1") || strings.Contains(out.String(), "2026-12-30\t") || strings.Contains(out.String(), "Miles") || !strings.Contains(out.String(), "Top: Bill\tBeta\t1") {
		t.Fatalf("days=1 stdout = %q", out.String())
	}
	out.Reset()
	if code := runListeningStats(st, "", 0, 2, &out, &errOut); code != 0 {
		t.Fatalf("days=2 code=%d stderr=%q", code, errOut.String())
	}
	// The aggregate streaks use the real clock (today is 2027-01-01), so only
	// the windowed totals and buckets are asserted here.
	if !strings.Contains(out.String(), "Total plays: 3") || !strings.Contains(out.String(), "Longest streak: 2 days") || !strings.Contains(out.String(), "Weekday: Wed") {
		t.Fatalf("days=2 stdout = %q", out.String())
	}
	// JSON honours the window, and composes with --query.
	out.Reset()
	if code := runListeningStatsJSON(st, "s:bill", 0, 1, &out, &errOut); code != 0 {
		t.Fatalf("json code=%d stderr=%q", code, errOut.String())
	}
	var got listeningStatsResult
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.TotalPlays != 1 || len(got.TopTracks) != 1 || got.TopTracks[0].ID != "b" || len(got.Days) != 1 || got.Days[0].Date != "2026-12-31" {
		t.Fatalf("windowed json = %+v", got)
	}
	// A window that excludes every play yields the empty payload.
	out.Reset()
	listeningStatsClock = func() time.Time { return time.Date(2027, 2, 1, 12, 0, 0, 0, time.UTC) }
	if code := runListeningStatsJSON(st, "", 0, 1, &out, &errOut); code != 0 {
		t.Fatalf("stale json code=%d", code)
	}
	got = listeningStatsResult{}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.TotalPlays != 0 || got.BusiestDay != nil || len(got.Days) != 0 || len(got.Weekdays) != 7 {
		t.Fatalf("stale json = %+v", got)
	}
}

func TestRunListeningStatsExportDaysWindow(t *testing.T) {
	st := seedListeningStatsStore(t)
	oldClock := listeningStatsClock
	listeningStatsClock = func() time.Time { return time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC) }
	t.Cleanup(func() { listeningStatsClock = oldClock })
	dir := t.TempDir()
	var out, errOut bytes.Buffer
	outPath := filepath.Join(dir, "today.m3u")
	if code := runListeningStatsExport(st, outPath, "", 1, false, false, &out, &errOut); code != 0 || out.String() != "Exported 1 tracks to "+outPath+"\n" {
		t.Fatalf("export: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "/m/a.mp3") || !strings.Contains(string(data), "/m/b.mp3") {
		t.Fatalf("windowed m3u = %q", string(data))
	}
	out.Reset()
	if code := runListeningStatsExport(st, outPath, "", 1, false, true, &out, &errOut); code != 0 || out.String() != "Would export 1 tracks to "+outPath+"\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
}
