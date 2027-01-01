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

func seedCSVStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "csv.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	for i, tr := range []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "Alpha", Artist: "Miles", Album: "Kind", Year: "1959", TrackNumber: "1", Genre: "Jazz", FileFormat: "MP3", Duration: 3 * time.Minute},
		{ID: "b", Path: "/m/b.flac", Title: `Hello, "World"`, Artist: "Bill, Jr.", Album: "Portrait", FileFormat: "FLAC", Duration: 2 * time.Minute},
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"a", "b"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, 0); err != nil {
			t.Fatal(err)
		}
	}
	return st
}

func TestParseArgsCSVFlag(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--export-playlist", "Road", "--export-out", "/tmp/r.csv", "--csv"},
		{"--playlist-tracks", "Road", "--export-out", "/tmp/r.csv", "--csv"},
		{"--export-playlist", "Road", "--export-out", "/tmp/r.csv", "--csv", "--dry-run"},
		{"--playlist-tracks", "Road", "--export-out", "/tmp/r.csv", "--csv", "--query", "s:miles", "--sort-by", "title", "--limit", "1"},
		{"--list-tracks", "--export-out", "/tmp/l.csv", "--csv"},
		{"--search", "a", "--export-out", "/tmp/s.csv", "--csv"},
		{"--history", "--export-out", "/tmp/h.csv", "--csv"},
		{"--top-played", "--export-out", "/tmp/t.csv", "--csv"},
		{"--export-queue", "/tmp/q.csv", "--csv"},
		{"--export-all-playlists", "--csv"},
		{"--listening-stats", "--listening-stats-export", "/tmp/s.csv", "--csv"},
		{"--listening-stats-json", "--listening-stats-export", "/tmp/s.csv", "--csv"},
		{"--duplicate-report", "--duplicate-report-m3u", "/tmp/d.csv", "--csv"},
		{"--duplicate-report-json", "--duplicate-report-m3u", "/tmp/d.csv", "--csv"},
		{"--play-log", "--play-log-m3u", "/tmp/p.csv", "--csv"},
		{"--play-log-json", "--play-log-m3u", "/tmp/p.csv", "--csv"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || !cli.csvExport {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--csv"},
		{"--csv", "--stats"},
		{"--playlist-tracks", "Road", "--csv"},
		{"--export-playlist", "Road", "--csv"},
		{"--search", "a", "--csv"},
		{"--list-tracks", "--csv"},
		{"--export-playlist", "Road", "--export-out", "/tmp/r.csv", "--csv", "--absolute"},
		{"--playlist-tracks", "Road", "--export-out", "/tmp/r.csv", "--csv", "--absolute"},
		{"--list-tracks", "--export-out", "/tmp/l.csv", "--csv", "--absolute"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--csv ") {
		t.Fatal("help missing --csv")
	}
}

func TestRunExportPlaylistCSV(t *testing.T) {
	st := seedCSVStore(t)
	dir := t.TempDir()
	var out, errOut bytes.Buffer
	path := filepath.Join(dir, "road.csv")
	if code := runExportPlaylist(st, "Road", path, "", "", 0, false, true, true, &out, &errOut); code != 0 || out.String() != "Would export 2 tracks to "+path+"\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("dry-run wrote file: %v", err)
	}
	out.Reset()
	if code := runExportPlaylist(st, "Road", path, "", "", 0, false, true, false, &out, &errOut); code != 0 || out.String() != "Exported 2 tracks to "+path+"\n" {
		t.Fatalf("export: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := "artist,title,album,album_artist,year,track_number,genre,duration_ms,format,path\n" +
		"Miles,Alpha,Kind,,1959,1,Jazz,180000,MP3,/m/a.mp3\n" +
		"\"Bill, Jr.\",\"Hello, \"\"World\"\"\",Portrait,,,,,120000,FLAC,/m/b.flac\n"
	if string(data) != want {
		t.Fatalf("csv = %q\nwant %q", string(data), want)
	}
	// --query and --limit narrow the CSV rows.
	out.Reset()
	sub := filepath.Join(dir, "sub.csv")
	if code := runExportPlaylist(st, "Road", sub, "s:bill", "", 0, false, true, false, &out, &errOut); code != 0 || out.String() != "Exported 1 tracks to "+sub+"\n" {
		t.Fatalf("filtered: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if data, _ := os.ReadFile(sub); strings.Contains(string(data), "/m/a.mp3") || !strings.Contains(string(data), "/m/b.flac") {
		t.Fatalf("filtered csv = %q", string(data))
	}
	out.Reset()
	one := filepath.Join(dir, "one.csv")
	if code := runExportPlaylist(st, "Road", one, "", "", 1, false, true, false, &out, &errOut); code != 0 || out.String() != "Exported 1 tracks to "+one+"\n" {
		t.Fatalf("limit: code=%d out=%q", code, out.String())
	}
	// Parent directories are created and empty playlists still write a header.
	st2 := seedCSVStore(t)
	out.Reset()
	nested := filepath.Join(dir, "nested", "deep", "road.csv")
	if code := runExportPlaylist(st2, "Road", nested, "zzz-no-match", "", 0, false, true, false, &out, &errOut); code != 0 || out.String() != "Exported 0 tracks to "+nested+"\n" {
		t.Fatalf("nested: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if data, _ := os.ReadFile(nested); string(data) != tracksCSVHeader+"\n" {
		t.Fatalf("empty csv = %q", string(data))
	}
}

func TestRunPlaylistTracksCSV(t *testing.T) {
	st := seedCSVStore(t)
	var out, errOut bytes.Buffer
	path := filepath.Join(t.TempDir(), "tracks.csv")
	if code := runPlaylistTracks(st, "Road", path, "t:alpha", "", 0, false, true, true, &out, &errOut); code != 0 || out.String() != "Would export 1 tracks to "+path+"\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runPlaylistTracks(st, "Road", path, "", "title", 0, false, true, false, &out, &errOut); code != 0 || out.String() != "Exported 2 tracks to "+path+"\n" {
		t.Fatalf("export: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// Sorted by title: Alpha before Hello, "World".
	if !strings.HasPrefix(string(data), tracksCSVHeader+"\nMiles,Alpha,") || !strings.Contains(string(data), "\"Hello, \"\"World\"\"\"") {
		t.Fatalf("csv = %q", string(data))
	}
	// Without --export-out the plain text listing still works; with it, M3U
	// export also still works when csv is false.
	out.Reset()
	m3u := filepath.Join(t.TempDir(), "tracks.m3u")
	if code := runPlaylistTracks(st, "Road", m3u, "", "", 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 2 tracks to "+m3u+"\n" {
		t.Fatalf("m3u: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if data, _ := os.ReadFile(m3u); !strings.HasPrefix(string(data), "#EXTM3U\n") {
		t.Fatalf("m3u = %q", string(data))
	}
	out.Reset()
	if code := runPlaylistTracks(st, "Missing", "", "", "", 0, false, true, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing playlist: code=%d err=%q", code, errOut.String())
	}
}

func TestCSVExportAllModes(t *testing.T) {
	st := seedCSVStore(t)
	if err := st.RecordPlayAt("a", time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("b", time.Date(2026, 12, 31, 11, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	var out, errOut bytes.Buffer
	checkCSV := func(label, path, summary string) {
		t.Helper()
		if out.String() != summary {
			t.Fatalf("%s: stdout = %q, want %q (stderr=%q)", label, out.String(), summary, errOut.String())
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s: read: %v", label, err)
		}
		if !strings.HasPrefix(string(data), tracksCSVHeader+"\n") {
			t.Fatalf("%s: csv missing header: %q", label, string(data))
		}
		out.Reset()
		errOut.Reset()
	}
	p := filepath.Join(dir, "list.csv")
	if code := runListTracks(st, p, false, true, "", "title", 1, false, &out, &errOut); code != 0 {
		t.Fatalf("list-tracks code=%d err=%q", code, errOut.String())
	}
	checkCSV("list-tracks", p, "Exported 1 tracks to "+p+"\n")
	if data, _ := os.ReadFile(p); strings.Count(string(data), "\n") != 2 {
		t.Fatalf("list-tracks rows = %q", string(data))
	}
	p = filepath.Join(dir, "search.csv")
	if code := runSearchExport(st, "s:miles", p, false, true, "", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("search code=%d err=%q", code, errOut.String())
	}
	checkCSV("search", p, "Exported 1 tracks to "+p+"\n")
	p = filepath.Join(dir, "history.csv")
	if code := runHistory(st, p, "", "", 2, 0, false, true, false, &out, &errOut); code != 0 {
		t.Fatalf("history code=%d err=%q", code, errOut.String())
	}
	checkCSV("history", p, "Exported 2 tracks to "+p+"\n")
	p = filepath.Join(dir, "top.csv")
	if code := runTopPlayed(st, p, "", "title", 1, 0, false, true, false, &out, &errOut); code != 0 {
		t.Fatalf("top-played code=%d err=%q", code, errOut.String())
	}
	checkCSV("top-played", p, "Exported 1 tracks to "+p+"\n")
	p = filepath.Join(dir, "queue.csv")
	if code := runExportQueue(st, p, "", false, true, "", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("export-queue code=%d err=%q", code, errOut.String())
	}
	// Empty queue still writes a CSV header and reports zero tracks.
	checkCSV("export-queue", p, "Exported 0 tracks to "+p+"\n")
	p = filepath.Join(dir, "listen.csv")
	if code := runListeningStatsExport(st, p, "", 0, false, true, false, &out, &errOut); code != 0 {
		t.Fatalf("listening-stats-export code=%d err=%q", code, errOut.String())
	}
	checkCSV("listening-stats-export", p, "Exported 2 tracks to "+p+"\n")
	p = filepath.Join(dir, "log.csv")
	if code := runPlayLogExport(st, p, "", 0, 0, false, true, false, &out, &errOut); code != 0 {
		t.Fatalf("play-log-export code=%d err=%q", code, errOut.String())
	}
	checkCSV("play-log-export", p, "Exported 2 tracks to "+p+"\n")
	if data, _ := os.ReadFile(p); strings.Count(string(data), "\n") != 3 {
		t.Fatalf("play-log rows (one per play) = %q", string(data))
	}
	// Duplicate report on a library without duplicates writes a header-only CSV.
	p = filepath.Join(dir, "dups.csv")
	if code := runDuplicateReportM3U(st, p, "", "", 0, false, true, false, &out, &errOut); code != 0 {
		t.Fatalf("duplicate-report-m3u code=%d err=%q", code, errOut.String())
	}
	checkCSV("duplicate-report-m3u", p, "Exported 0 tracks to "+p+"\n")
	// Dry run previews without writing.
	p = filepath.Join(dir, "dry.csv")
	if code := runListTracks(st, p, false, true, "", "", 0, true, &out, &errOut); code != 0 || out.String() != "Would export 2 tracks to "+p+"\n" {
		t.Fatalf("dry: code=%d out=%q", code, out.String())
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Fatalf("dry-run wrote %s", p)
	}
	// export-all-playlists writes .csv files instead of .m3u.
	out.Reset()
	allDir := filepath.Join(dir, "all")
	if code := runExportAllPlaylists(st, allDir, "", "", 0, false, true, false, &out, &errOut); code != 0 {
		t.Fatalf("export-all code=%d err=%q", code, errOut.String())
	}
	entries, err := os.ReadDir(allDir)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range entries {
		if e.Name() == "Road.csv" {
			found = true
			data, _ := os.ReadFile(filepath.Join(allDir, e.Name()))
			if !strings.HasPrefix(string(data), tracksCSVHeader+"\n") {
				t.Fatalf("Road.csv = %q", string(data))
			}
		}
		if strings.HasSuffix(e.Name(), ".m3u") {
			t.Fatalf("unexpected m3u file %s", e.Name())
		}
	}
	if !found {
		t.Fatalf("Road.csv not written: %v", entries)
	}
}
