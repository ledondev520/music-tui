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

func seedGenreCLIStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "genres.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	for i, tr := range []library.Track{
		{ID: "j1", Path: "/m/j1.mp3", Title: "One", Artist: "Miles", Album: "Kind", Genre: "Jazz", FileFormat: "MP3", Duration: 2 * time.Minute},
		{ID: "j2", Path: "/m/j2.flac", Title: "Two", Artist: "Miles", Album: "Kind", Genre: "Jazz", FileFormat: "FLAC", Duration: 3 * time.Minute},
		{ID: "j3", Path: "/m/j3.mp3", Title: "Three", Artist: "John", Album: "Giant", Genre: "jazz", FileFormat: "MP3", Duration: time.Minute},
		{ID: "r1", Path: "/m/r1.mp3", Title: "Four", Artist: "Bill", Album: "Portrait", Genre: "rock", FileFormat: "MP3", Duration: 90 * time.Second},
		{ID: "n1", Path: "/m/n1.mp3", Title: "Five", Artist: "Nobody", Album: "None", Genre: "", FileFormat: "MP3", Duration: time.Minute},
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	return st
}

func TestParseArgsGenres(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, tc := range []struct {
		args []string
		get  func(cliArgs) bool
	}{
		{[]string{"--list-genres"}, func(c cliArgs) bool { return c.listGenres }},
		{[]string{"--list-genres-json", "--sort-by", "tracks", "--limit", "1"}, func(c cliArgs) bool { return c.listGenresJSON && c.sortBy == "tracks" && c.historyLimit == 1 }},
		{[]string{"--export-genres", "--export-dir", "/tmp/out"}, func(c cliArgs) bool { return c.exportGenres && c.exportDir == "/tmp/out" }},
		{[]string{"--export-genres", "--csv", "--query", "miles"}, func(c cliArgs) bool { return c.exportGenres && c.csvExport && c.exportQuery == "miles" }},
		{[]string{"--export-genres", "--absolute", "--dry-run"}, func(c cliArgs) bool { return c.exportGenres && c.absoluteExport && c.dryRun }},
	} {
		cli := parseArgsFull(tc.args, &out, &errOut)
		if !cli.run || cli.code != 0 || !tc.get(cli) {
			t.Fatalf("%v: cli = %+v stderr=%q", tc.args, cli, errOut.String())
		}
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--list-genres ", "--list-genres-json", "--export-genres"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %q", want)
		}
	}
	for _, args := range [][]string{
		{"--list-genres", "--sort-by", "artist"},
		{"--export-genres", "--sort-by", "album"},
		{"--export-genres", "--limit", "0"},
		{"--list-genres", "--query", " "},
		{"--list-genres", "--stats"},
		{"--export-genres", "--list-genres"},
		{"--list-genres", "--list-genres-json"},
		{"--export-genres", "--export-albums"},
		{"--export-artists", "--export-genres"},
		{"--export-dir", "/tmp/out"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunListAndExportGenres(t *testing.T) {
	st := seedGenreCLIStore(t)
	var out, errOut bytes.Buffer
	if code := runListGenres(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("list code=%d err=%q", code, errOut.String())
	}
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	want := []string{"jazz\t2\t3\t360000\tFLAC", "rock\t1\t1\t90000\tMP3", "2 genres"}
	if strings.Join(lines, "|") != strings.Join(want, "|") {
		t.Fatalf("genres = %q, want %q", lines, want)
	}
	out.Reset()
	if code := runListGenresJSON(st, "", "tracks", 1, &out, &errOut); code != 0 {
		t.Fatalf("json code=%d err=%q", code, errOut.String())
	}
	var got []genreListGroup
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Genre != "jazz" || got[0].Artists != 2 || got[0].Tracks != 3 || got[0].BestFormat != "FLAC" || got[0].DurationMs != 360000 {
		t.Fatalf("json = %+v", got)
	}
	// Query on member artist name.
	out.Reset()
	if code := runListGenres(st, "miles", "", 0, &out, &errOut); code != 0 || out.String() != "jazz\t2\t3\t360000\tFLAC\n1 genres\n" {
		t.Fatalf("filtered = %q", out.String())
	}
	// Export both genres.
	dir := t.TempDir()
	out.Reset()
	if code := runExportGenreGroups(st, dir, "", "", 0, false, false, true, &out, &errOut); code != 0 || out.String() != "Would export 2 genres to "+dir+"\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("dry created files: %v", entries)
	}
	out.Reset()
	if code := runExportGenreGroups(st, dir, "", "", 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 2 genres to "+dir+"\n" {
		t.Fatalf("export: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	jazz, err := os.ReadFile(filepath.Join(dir, "jazz.m3u"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(jazz), ".mp3\n")+strings.Count(string(jazz), ".flac\n") != 3 || strings.Contains(string(jazz), "/m/r1.mp3") {
		t.Fatalf("Jazz.m3u = %q", string(jazz))
	}
	if _, err := os.Stat(filepath.Join(dir, "rock.m3u")); err != nil {
		t.Fatal(err)
	}
	// Second run does not overwrite.
	out.Reset()
	if code := runExportGenreGroups(st, dir, "", "", 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("second code=%d err=%q", code, errOut.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "jazz-2.m3u")); err != nil {
		t.Fatalf("second Jazz export missing: %v", err)
	}
	// CSV export.
	cdir := t.TempDir()
	out.Reset()
	if code := runExportGenreGroups(st, cdir, "rock", "", 0, false, true, false, &out, &errOut); code != 0 || out.String() != "Exported 1 genres to "+cdir+"\n" {
		t.Fatalf("csv: code=%d out=%q", code, out.String())
	}
	csv, err := os.ReadFile(filepath.Join(cdir, "rock.csv"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(csv), tracksCSVHeader+"\n") || strings.Count(string(csv), "\n") != 2 {
		t.Fatalf("rock csv = %q", string(csv))
	}
	// Empty library.
	empty, _ := store.Open(filepath.Join(t.TempDir(), "e.db"))
	defer func() { _ = empty.Close() }()
	out.Reset()
	if code := runListGenresJSON(empty, "", "", 0, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("empty json = %q", out.String())
	}
	out.Reset()
	if code := runListGenres(empty, "", "", 0, &out, &errOut); code != 0 || out.String() != "0 genres\n" {
		t.Fatalf("empty = %q", out.String())
	}
}
