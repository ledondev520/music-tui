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

func seedDuplicateSortStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "dups.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	for i, tr := range []library.Track{
		{ID: "b1", Path: "/m/b1.mp3", Title: "Blue", Artist: "Miles", Album: "Kind", FileFormat: "MP3"},
		{ID: "b2", Path: "/m/b2.flac", Title: "Blue", Artist: "Miles", Album: "Kind", FileFormat: "FLAC"},
		{ID: "b3", Path: "/m/b3.mp3", Title: "Blue", Artist: "Miles", Album: "Kind", FileFormat: "MP3"},
		{ID: "g1", Path: "/m/g1.mp3", Title: "Green", Artist: "Bill", Album: "Portrait", FileFormat: "MP3"},
		{ID: "g2", Path: "/m/g2.wav", Title: "Green", Artist: "Bill", Album: "Portrait", FileFormat: "WAV"},
		{ID: "r1", Path: "/m/r1.mp3", Title: "Red", Artist: "Cannonball", Album: "Else", FileFormat: "MP3"},
		{ID: "r2", Path: "/m/r2.mp3", Title: "Red", Artist: "Cannonball", Album: "Else", FileFormat: "MP3"},
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	return st
}

func TestParseArgsDuplicateReportSortBy(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--duplicate-report"},
		{"--duplicate-report", "--sort-by", "identity"},
		{"--duplicate-report", "--sort-by", "count"},
		{"--duplicate-report-json", "--sort-by", "quality"},
		{"--duplicate-report", "--sort-by", "count", "--duplicate-report-m3u", "/tmp/d.m3u"},
		{"--duplicate-report", "--sort-by", "count", "--duplicate-report-m3u-all", "/tmp/d.m3u"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--duplicate-report", "--sort-by", "nope"},
		{"--duplicate-report-json", "--sort-by", "title"},
		{"--stats", "--sort-by", "count"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "identity|count|quality") {
		t.Fatal("help missing duplicate report sort fields")
	}
}

func TestRunDuplicateReportSortBy(t *testing.T) {
	st := seedDuplicateSortStore(t)
	var out, errOut bytes.Buffer
	// Identity order (default): Green, Red, Blue.
	if code := runDuplicateReport(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("identity: code=%d err=%q", code, errOut.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 4 || !strings.HasPrefix(lines[0], "Bill\tPortrait\tGreen") {
		t.Fatalf("identity report = %q", out.String())
	}
	// Count descending: Blue (3) first, then Green/Red in identity order.
	out.Reset()
	if code := runDuplicateReport(st, "", "count", 0, &out, &errOut); code != 0 {
		t.Fatalf("count: code=%d err=%q", code, errOut.String())
	}
	lines = strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 4 || !strings.HasPrefix(lines[0], "Miles\tKind\tBlue\t3") || !strings.HasPrefix(lines[1], "Bill\tPortrait\tGreen\t2") {
		t.Fatalf("count report = %q", out.String())
	}
	// Quality ascending: MP3 best (Red), WAV (Green), FLAC (Blue).
	out.Reset()
	if code := runDuplicateReportJSON(st, "", "quality", 0, &out, &errOut); code != 0 {
		t.Fatalf("quality json: code=%d err=%q", code, errOut.String())
	}
	data := out.String()
	red, green, blue := strings.Index(data, `"Red"`), strings.Index(data, `"Green"`), strings.Index(data, `"Blue"`)
	if red < 0 || green < red || blue < green {
		t.Fatalf("quality json order wrong:\n%s", data)
	}
	// Sorting happens before --limit: count + limit 1 keeps only Blue.
	out.Reset()
	if code := runDuplicateReport(st, "", "count", 1, &out, &errOut); code != 0 || strings.Count(out.String(), "\n") != 2 || !strings.Contains(out.String(), "Blue") {
		t.Fatalf("count limit 1 = %q", out.String())
	}
	// M3U exports follow the sort order too (best member per group).
	dir := t.TempDir()
	m3u := filepath.Join(dir, "best.m3u")
	out.Reset()
	if code := runDuplicateReportM3U(st, m3u, "", "count", 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("m3u count: code=%d err=%q", code, errOut.String())
	}
	b, err := os.ReadFile(m3u)
	if err != nil {
		t.Fatal(err)
	}
	text := string(b)
	if strings.Index(text, "/m/b2.flac") > strings.Index(text, "/m/g2.wav") || strings.Index(text, "/m/g2.wav") > strings.Index(text, "/m/r1.mp3") {
		t.Fatalf("m3u count order wrong:\n%s", text)
	}
	// All-members export sorts groups by quality first (Red before Blue).
	all := filepath.Join(dir, "all.m3u")
	out.Reset()
	if code := runDuplicateReportM3UAll(st, all, "", "quality", 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("m3u-all quality: code=%d err=%q", code, errOut.String())
	}
	b, err = os.ReadFile(all)
	if err != nil {
		t.Fatal(err)
	}
	text = string(b)
	if strings.Index(text, "/m/r1.mp3") > strings.Index(text, "/m/b2.flac") {
		t.Fatalf("m3u-all quality order wrong:\n%s", text)
	}
}
