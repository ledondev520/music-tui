package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func seedDuplicateExportStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "dups.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	for i, tr := range []library.Track{
		{ID: "a1", Path: "/m/blue.mp3", Title: "Blue", Artist: "Miles", Album: "Kind", FileFormat: "MP3"},
		{ID: "a2", Path: "/m/blue.flac", Title: "Blue", Artist: "Miles", Album: "Kind", FileFormat: "FLAC"},
		{ID: "b1", Path: "/m/green.wav", Title: "Green", Artist: "Bill", Album: "Portrait", FileFormat: "WAV"},
		{ID: "b2", Path: "/m/green.mp3", Title: "Green", Artist: "Bill", Album: "Portrait", FileFormat: "MP3"},
		{ID: "s1", Path: "/m/solo.mp3", Title: "Solo", Artist: "Cannonball", Album: "Else", FileFormat: "MP3"},
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	return st
}

func TestParseArgsDuplicateReportM3UAll(t *testing.T) {
	var out, errOut bytes.Buffer
	accept := [][]string{
		{"--duplicate-report", "--duplicate-report-m3u-all", "/tmp/all.m3u"},
		{"--duplicate-report-json", "--duplicate-report-m3u-all", "/tmp/all.m3u"},
		{"--duplicate-report", "--duplicate-report-m3u-all", "/tmp/all.m3u", "--dry-run"},
		{"--duplicate-report", "--duplicate-report-m3u-all", "/tmp/all.m3u", "--absolute"},
		{"--duplicate-report", "--duplicate-report-m3u-all", "/tmp/all.csv", "--csv"},
		{"--duplicate-report", "--query", "s:miles", "--limit", "1", "--duplicate-report-m3u-all", "/tmp/all.m3u"},
	}
	for _, args := range accept {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || cli.duplicateReportM3UAll == "" {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	reject := [][]string{
		{"--duplicate-report-m3u-all", "/tmp/all.m3u"},
		{"--duplicate-report", "--duplicate-report-m3u-all"},
		{"--duplicate-report", "--duplicate-report-m3u-all", " "},
		{"--duplicate-report-m3u-all", "/tmp/all.m3u", "--stats"},
		{"--duplicate-report", "--duplicate-report-m3u", "/tmp/a.m3u", "--duplicate-report-m3u-all", "/tmp/b.m3u"},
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
	if !strings.Contains(out.String(), "--duplicate-report-m3u-all") {
		t.Fatal("help missing --duplicate-report-m3u-all")
	}
}

func TestRunDuplicateReportM3UAll(t *testing.T) {
	st := seedDuplicateExportStore(t)
	dir := t.TempDir()
	outPath := filepath.Join(dir, "all.m3u")
	var out, errOut bytes.Buffer
	if code := runDuplicateReportM3UAll(st, outPath, "", "", 0, false, false, true, &out, &errOut); code != 0 || out.String() != "Would export 4 tracks to "+outPath+"\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if _, err := os.Stat(outPath); !os.IsNotExist(err) {
		t.Fatalf("dry-run created file: %v", err)
	}
	out.Reset()
	if code := runDuplicateReportM3UAll(st, outPath, "", "", 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 4 tracks to "+outPath+"\n" {
		t.Fatalf("export: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	got := string(data)
	for _, p := range []string{"/m/blue.mp3\n", "/m/blue.flac\n", "/m/green.wav\n", "/m/green.mp3\n"} {
		if !strings.Contains(got, p) {
			t.Fatalf("all-members m3u missing %q: %q", p, got)
		}
	}
	if strings.Contains(got, "/m/solo.mp3") {
		t.Fatalf("all-members m3u contains non-duplicate track: %q", got)
	}
	// Query filter narrows to one group's members; limit caps groups.
	out.Reset()
	filtered := filepath.Join(dir, "miles.m3u")
	if code := runDuplicateReportM3UAll(st, filtered, "s:miles", "", 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 2 tracks to "+filtered+"\n" {
		t.Fatalf("filtered: code=%d out=%q", code, out.String())
	}
	if data, _ := os.ReadFile(filtered); strings.Contains(string(data), "/m/green") || !strings.Contains(string(data), "/m/blue.mp3") || !strings.Contains(string(data), "/m/blue.flac") {
		t.Fatalf("filtered m3u = %q", string(data))
	}
	out.Reset()
	limited := filepath.Join(dir, "one.m3u")
	if code := runDuplicateReportM3UAll(st, limited, "", "", 1, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 2 tracks to "+limited+"\n" {
		t.Fatalf("limited: code=%d out=%q", code, out.String())
	}
	// CSV output uses the shared header with all four rows.
	out.Reset()
	csvPath := filepath.Join(dir, "all.csv")
	if code := runDuplicateReportM3UAll(st, csvPath, "", "", 0, false, true, false, &out, &errOut); code != 0 {
		t.Fatalf("csv: code=%d err=%q", code, errOut.String())
	}
	if data, _ := os.ReadFile(csvPath); !strings.HasPrefix(string(data), tracksCSVHeader+"\n") || strings.Count(string(data), "\n") != 5 {
		t.Fatalf("csv = %q", string(data))
	}
	// Empty report writes a header-only file.
	empty, err := store.Open(filepath.Join(t.TempDir(), "empty.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = empty.Close() }()
	out.Reset()
	emptyPath := filepath.Join(dir, "empty.m3u")
	if code := runDuplicateReportM3UAll(empty, emptyPath, "", "", 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 0 tracks to "+emptyPath+"\n" {
		t.Fatalf("empty: code=%d out=%q", code, out.String())
	}
	if data, _ := os.ReadFile(emptyPath); string(data) != "#EXTM3U\n" {
		t.Fatalf("empty m3u = %q", string(data))
	}
}
