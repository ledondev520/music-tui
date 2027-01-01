package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
)

func TestParseArgsExportGroups(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, tc := range []struct {
		args []string
		get  func(cliArgs) bool
	}{
		{[]string{"--export-albums"}, func(c cliArgs) bool { return c.exportAlbums }},
		{[]string{"--export-artists", "--export-dir", "/tmp/out"}, func(c cliArgs) bool { return c.exportArtists && c.exportDir == "/tmp/out" }},
		{[]string{"--export-albums", "--sort-by", "tracks", "--limit", "2", "--dry-run"}, func(c cliArgs) bool { return c.exportAlbums && c.sortBy == "tracks" && c.historyLimit == 2 && c.dryRun }},
		{[]string{"--export-artists", "--absolute", "--query", "miles"}, func(c cliArgs) bool {
			return c.exportArtists && c.absoluteExport && c.exportQuery == "miles"
		}},
		{[]string{"--export-artists", "--csv", "--query", "miles"}, func(c cliArgs) bool {
			return c.exportArtists && c.csvExport && c.exportQuery == "miles"
		}},
		{[]string{"--export-all-playlists", "--export-dir", "/tmp/out"}, func(c cliArgs) bool { return c.exportAllPlaylists && c.exportDir == "/tmp/out" }},
	} {
		cli := parseArgsFull(tc.args, &out, &errOut)
		if !cli.run || cli.code != 0 || !tc.get(cli) {
			t.Fatalf("%v: cli = %+v stderr=%q", tc.args, cli, errOut.String())
		}
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--export-albums", "--export-artists"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %q", want)
		}
	}
	for _, args := range [][]string{
		{"--export-albums", "--sort-by", "name"},
		{"--export-artists", "--sort-by", "artist"},
		{"--export-artists", "--limit", "0"},
		{"--export-albums", "--query", " "},
		{"--export-albums", "--list-albums"},
		{"--export-artists", "--stats"},
		{"--export-albums", "--export-artists"},
		{"--export-dir", "/tmp/out"},
		{"--export-albums", "--export-all-playlists"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunExportAlbumAndArtistGroups(t *testing.T) {
	st := seedListGroupsStore(t)
	dir := t.TempDir()
	var out, errOut bytes.Buffer
	if code := runExportAlbumGroups(st, dir, "", "", 0, false, false, true, &out, &errOut); code != 0 || out.String() != "Would export 3 albums to "+dir+"\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("dry-run created files: %v", entries)
	}
	out.Reset()
	if code := runExportAlbumGroups(st, dir, "", "", 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 3 albums to "+dir+"\n" {
		t.Fatalf("export: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	kind, err := os.ReadFile(filepath.Join(dir, "Miles - Kind.m3u"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(kind), "/m/a1.mp3\n") || !strings.Contains(string(kind), "/m/a2.flac\n") || strings.Contains(string(kind), "/m/c1.mp3") {
		t.Fatalf("Kind m3u = %q", string(kind))
	}
	if _, err := os.Stat(filepath.Join(dir, "Bill - Portrait.m3u")); err != nil {
		t.Fatal(err)
	}
	// Second export does not overwrite: unique -2 suffix.
	out.Reset()
	if code := runExportAlbumGroups(st, dir, "", "", 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("second export code=%d err=%q", code, errOut.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "Miles - Kind.m3u")); err != nil {
		t.Fatalf("Kind export missing: %v", err)
	}
	// Query + limit + sort: only Kind.
	out.Reset()
	qdir := t.TempDir()
	if code := runExportAlbumGroups(st, qdir, "kind", "tracks", 1, true, false, false, &out, &errOut); code != 0 || out.String() != "Exported 1 albums to "+qdir+"\n" {
		t.Fatalf("filtered: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if data, _ := os.ReadFile(filepath.Join(qdir, "Miles - Kind.m3u")); !strings.Contains(string(data), "file:///m/a1.mp3") && !strings.Contains(string(data), "/m/a1.mp3\n") {
		t.Fatalf("absolute m3u = %q", string(data))
	}
	// Artists export with CSV.
	adir := t.TempDir()
	out.Reset()
	if code := runExportArtistGroups(st, adir, "", "", 0, false, true, false, &out, &errOut); code != 0 || out.String() != "Exported 2 artists to "+adir+"\n" {
		t.Fatalf("artists: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	miles, err := os.ReadFile(filepath.Join(adir, "Miles.csv"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(miles), tracksCSVHeader+"\n") || strings.Count(string(miles), "\n") != 4 {
		t.Fatalf("Miles csv = %q", string(miles))
	}
	// Artist query matches member album names; dry-run.
	out.Reset()
	if code := runExportArtistGroups(st, adir, "someday", "albums", 0, false, false, true, &out, &errOut); code != 0 || out.String() != "Would export 1 artists to "+adir+"\n" {
		t.Fatalf("artist dry: code=%d out=%q", code, out.String())
	}
	// Empty library.
	edir := t.TempDir()
	out.Reset()
	if code := runExportAlbumGroups(openTestStore(t), edir, "", "", 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 0 albums to "+edir+"\n" {
		t.Fatalf("empty: code=%d out=%q", code, out.String())
	}
}

func TestExportGroupViewsSkipUnchangedFiles(t *testing.T) {
	st := seedListGroupsStore(t)
	dir := t.TempDir()
	var out, errOut bytes.Buffer
	if code := runExportAlbumGroups(st, dir, "", "", 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("first: code=%d err=%q", code, errOut.String())
	}
	before, _ := os.ReadFile(filepath.Join(dir, "Miles - Kind.m3u"))
	// Identical second run: no -2 copies created.
	out.Reset()
	if code := runExportAlbumGroups(st, dir, "", "", 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 3 albums to "+dir+"\n" {
		t.Fatalf("second: code=%d out=%q", code, out.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "Miles - Kind-2.m3u")); !os.IsNotExist(err) {
		t.Fatalf("unchanged export created a copy: %v", err)
	}
	after, _ := os.ReadFile(filepath.Join(dir, "Miles - Kind.m3u"))
	if string(before) != string(after) {
		t.Fatal("unchanged export modified existing file")
	}
	// Changed album writes a new -2 file while other albums stay single.
	if err := st.UpsertTrack(library.Track{ID: "a3", Path: "/m/a3.mp3", Title: "Three", Artist: "Miles", Album: "Kind", FileFormat: "MP3", Duration: 30 * time.Second}, 99); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runExportAlbumGroups(st, dir, "", "", 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("third: code=%d err=%q", code, errOut.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "Miles - Kind-2.m3u")); err != nil {
		t.Fatalf("changed album missing -2 file: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "Bill - Portrait-2.m3u")); !os.IsNotExist(err) {
		t.Fatalf("unchanged Bill album created a copy: %v", err)
	}
}

func TestExportAllPlaylistsSkipUnchangedFiles(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	dir := t.TempDir()
	var out, errOut bytes.Buffer
	if code := runExportAllPlaylists(st, dir, "", "", 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("first: code=%d err=%q", code, errOut.String())
	}
	out.Reset()
	entriesBefore, _ := os.ReadDir(dir)
	if code := runExportAllPlaylists(st, dir, "", "", 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("second: code=%d err=%q", code, errOut.String())
	}
	entriesAfter, _ := os.ReadDir(dir)
	if len(entriesAfter) != len(entriesBefore) {
		t.Fatalf("identical re-export created files: %d -> %d", len(entriesBefore), len(entriesAfter))
	}
}
