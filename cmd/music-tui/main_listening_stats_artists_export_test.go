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

func seedArtistExportStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "artists.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	for _, tr := range []library.Track{
		{ID: "m1", Path: "/m/m1.mp3", Title: "Alpha", Artist: "Miles", Album: "Kind", Duration: 3 * time.Minute},
		{ID: "m2", Path: "/m/m2.mp3", Title: "Zeta", Artist: "Miles", Album: "Kind", Duration: 3 * time.Minute},
		{ID: "b1", Path: "/m/b1.mp3", Title: "Beta", Artist: "Bill", Album: "Portrait", Duration: 2 * time.Minute},
		{ID: "c1", Path: "/m/c1.mp3", Title: "Gamma", Artist: "Cannonball", Album: "Else", Duration: 2 * time.Minute},
	} {
		if err := st.UpsertTrack(tr, 1); err != nil {
			t.Fatal(err)
		}
	}
	old := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	now := time.Now().UTC()
	for _, call := range []struct {
		id string
		at time.Time
	}{{"m1", old}, {"m2", old.Add(time.Hour)}, {"b1", now}, {"c1", now}} {
		if err := st.RecordPlayAt(call.id, call.at); err != nil {
			t.Fatal(err)
		}
	}
	return st
}

func TestParseArgsListeningStatsExportArtists(t *testing.T) {
	var out, errOut bytes.Buffer
	accept := [][]string{
		{"--listening-stats", "--listening-stats-export-artists", "/tmp/artists.m3u"},
		{"--listening-stats-json", "--listening-stats-export-artists", "/tmp/artists.m3u"},
		{"--listening-stats", "--listening-stats-export-artists", "/tmp/artists.m3u", "--dry-run"},
		{"--listening-stats", "--listening-stats-export-artists", "/tmp/artists.m3u", "--absolute"},
		{"--listening-stats", "--listening-stats-export-artists", "/tmp/artists.csv", "--csv"},
		{"--listening-stats", "--query", "miles", "--listening-stats-export-artists", "/tmp/artists.m3u"},
		{"--listening-stats", "--listening-stats-days", "7", "--listening-stats-export-artists", "/tmp/artists.m3u"},
	}
	for _, args := range accept {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || cli.listeningStatsExportArtists != args[len(args)-1] && cli.listeningStatsExportArtists == "" {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	reject := [][]string{
		{"--listening-stats-export-artists", "/tmp/artists.m3u"},
		{"--listening-stats", "--listening-stats-export-artists"},
		{"--listening-stats", "--listening-stats-export-artists", "  "},
		{"--listening-stats-export-artists", "/tmp/artists.m3u", "--stats"},
		{"--stats", "--listening-stats-export-artists", "/tmp/artists.m3u"},
		{"--listening-stats", "--listening-stats-export", "/tmp/a.m3u", "--listening-stats-export-artists", "/tmp/b.m3u"},
	}
	for _, args := range reject {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--listening-stats-export-artists") {
		t.Fatal("help missing --listening-stats-export-artists")
	}
}

func TestRunListeningStatsExportArtists(t *testing.T) {
	st := seedArtistExportStore(t)
	dir := t.TempDir()
	outPath := filepath.Join(dir, "artists.m3u")
	var out, errOut bytes.Buffer
	// Dry run writes nothing.
	if code := runListeningStatsExportArtists(st, outPath, "", 0, false, false, true, &out, &errOut); code != 0 || out.String() != "Would export 4 tracks to "+outPath+"\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if _, err := os.Stat(outPath); !os.IsNotExist(err) {
		t.Fatalf("dry-run created file: %v", err)
	}
	// Artist ranking: Miles (2 plays) first with its tracks by title, then
	// Bill and Cannonball (1 play each, alphabetical) — different from the
	// play-count-only order which would sort all four by title.
	out.Reset()
	if code := runListeningStatsExportArtists(st, outPath, "", 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 4 tracks to "+outPath+"\n" {
		t.Fatalf("export: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	want := "#EXTM3U\n#EXTINF:180,Miles - Alpha\n/m/m1.mp3\n#EXTINF:180,Miles - Zeta\n/m/m2.mp3\n#EXTINF:120,Bill - Beta\n/m/b1.mp3\n#EXTINF:120,Cannonball - Gamma\n/m/c1.mp3\n"
	if string(data) != want {
		t.Fatalf("m3u = %q, want %q", string(data), want)
	}
	// --absolute writes absolute paths.
	out.Reset()
	absPath := filepath.Join(dir, "abs.m3u")
	if code := runListeningStatsExportArtists(st, absPath, "", 0, true, false, false, &out, &errOut); code != 0 {
		t.Fatalf("absolute: code=%d err=%q", code, errOut.String())
	}
	if data, _ := os.ReadFile(absPath); !strings.Contains(string(data), "/m/m1.mp3") {
		t.Fatalf("absolute m3u = %q", string(data))
	}
	// --csv writes the shared CSV header.
	out.Reset()
	csvPath := filepath.Join(dir, "artists.csv")
	if code := runListeningStatsExportArtists(st, csvPath, "", 0, false, true, false, &out, &errOut); code != 0 {
		t.Fatalf("csv: code=%d err=%q", code, errOut.String())
	}
	if data, _ := os.ReadFile(csvPath); !strings.HasPrefix(string(data), tracksCSVHeader+"\n") || strings.Count(string(data), "\n") != 5 {
		t.Fatalf("csv = %q", string(data))
	}
	// Query filter narrows the exported artists.
	out.Reset()
	filtered := filepath.Join(dir, "bill.m3u")
	if code := runListeningStatsExportArtists(st, filtered, "s:bill", 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 1 tracks to "+filtered+"\n" {
		t.Fatalf("filtered: code=%d out=%q", code, out.String())
	}
	if data, _ := os.ReadFile(filtered); strings.Contains(string(data), "/m/m1.mp3") || !strings.Contains(string(data), "/m/b1.mp3") {
		t.Fatalf("filtered m3u = %q", string(data))
	}
	// Days window of 1 day drops the one-month-old Miles plays.
	out.Reset()
	today := filepath.Join(dir, "today.m3u")
	if code := runListeningStatsExportArtists(st, today, "", 1, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 2 tracks to "+today+"\n" {
		t.Fatalf("days: code=%d out=%q", code, out.String())
	}
	if data, _ := os.ReadFile(today); strings.Contains(string(data), "/m/m1.mp3") || !strings.Contains(string(data), "/m/b1.mp3") || !strings.Contains(string(data), "/m/c1.mp3") {
		t.Fatalf("days m3u = %q", string(data))
	}
	// Empty log writes a header-only file.
	empty, err := store.Open(filepath.Join(t.TempDir(), "empty.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = empty.Close() }()
	out.Reset()
	emptyPath := filepath.Join(dir, "empty.m3u")
	if code := runListeningStatsExportArtists(empty, emptyPath, "", 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 0 tracks to "+emptyPath+"\n" {
		t.Fatalf("empty: code=%d out=%q", code, out.String())
	}
	if data, _ := os.ReadFile(emptyPath); string(data) != "#EXTM3U\n" {
		t.Fatalf("empty m3u = %q", string(data))
	}
}
