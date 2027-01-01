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
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || !cli.csvExport {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--csv"},
		{"--csv", "--stats"},
		{"--export-playlist", "Road", "--csv"},
		{"--playlist-tracks", "Road", "--csv"},
		{"--export-playlist", "Road", "--export-out", "/tmp/r.csv", "--csv", "--absolute"},
		{"--playlist-tracks", "Road", "--export-out", "/tmp/r.csv", "--csv", "--absolute"},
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
	if code := runPlaylistTracks(st, "Road", path, "t:alpha", "", 0, true, true, &out, &errOut); code != 0 || out.String() != "Would export 1 tracks to "+path+"\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runPlaylistTracks(st, "Road", path, "", "title", 0, true, false, &out, &errOut); code != 0 || out.String() != "Exported 2 tracks to "+path+"\n" {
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
	if code := runPlaylistTracks(st, "Road", m3u, "", "", 0, false, false, &out, &errOut); code != 0 || out.String() != "Exported 2 tracks to "+m3u+"\n" {
		t.Fatalf("m3u: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if data, _ := os.ReadFile(m3u); !strings.HasPrefix(string(data), "#EXTM3U\n") {
		t.Fatalf("m3u = %q", string(data))
	}
	out.Reset()
	if code := runPlaylistTracks(st, "Missing", "", "", "", 0, true, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing playlist: code=%d err=%q", code, errOut.String())
	}
}
