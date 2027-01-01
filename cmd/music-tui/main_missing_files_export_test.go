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

func TestParseArgsMissingFilesExport(t *testing.T) {
	var out, errOut bytes.Buffer
	accept := [][]string{
		{"--missing-files", "--export-out", "/tmp/missing.m3u"},
		{"--missing-files-json", "--export-out", "/tmp/missing.m3u"},
		{"--missing-files", "--export-out", "/tmp/missing.m3u", "--dry-run"},
		{"--missing-files", "--export-out", "/tmp/missing.m3u", "--absolute"},
		{"--missing-files", "--export-out", "/tmp/missing.csv", "--csv"},
		{"--missing-files", "--query", "alpha", "--export-out", "/tmp/missing.m3u"},
		{"--missing-files", "--sort-by", "title", "--limit", "1", "--export-out", "/tmp/missing.m3u"},
	}
	for _, args := range accept {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || cli.exportOut == "" {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	reject := [][]string{
		{"--export-out", "/tmp/x.m3u"},
		{"--missing-files", "--export-out", "  "},
		{"--missing-files", "--export-out", "/tmp/x.csv", "--csv", "--absolute"},
		{"--missing-files", "--export-out", "/tmp/x.m3u", "--stats"},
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
	if !strings.Contains(out.String(), "--missing-files") || !strings.Contains(out.String(), "--export-out <path>") {
		t.Fatal("help missing --missing-files export mention")
	}
}

func TestRunMissingFilesExport(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "missing-export.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	dir := t.TempDir()
	present := filepath.Join(dir, "present.mp3")
	if err := os.WriteFile(present, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	gone1 := filepath.Join(dir, "gone1.mp3")
	gone2 := filepath.Join(dir, "gone2.flac")
	for i, tr := range []library.Track{
		{ID: "ok", Path: present, Title: "Present", Artist: "Y"},
		{ID: "m1", Path: gone1, Title: "Alpha", Artist: "X", Album: "Old", Duration: 2 * 60e9},
		{ID: "m2", Path: gone2, Title: "Beta", AlbumArtist: "Comp Artist", FileFormat: "FLAC", Duration: 3e9},
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	// Dry run prints the preview and writes nothing.
	dry := filepath.Join(dir, "missing.m3u")
	if code := runMissingFilesExport(st, dry, "", "", 0, false, false, true, &out, &errOut); code != 0 || out.String() != "Would export 2 tracks to "+dry+"\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if _, err := os.Stat(dry); !os.IsNotExist(err) {
		t.Fatalf("dry-run created file: %v", err)
	}
	// Default order (library default): Comp Artist (Beta) then X (Alpha).
	out.Reset()
	if code := runMissingFilesExport(st, dry, "", "", 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 2 tracks to "+dry+"\n" {
		t.Fatalf("export: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	data, err := os.ReadFile(dry)
	if err != nil {
		t.Fatal(err)
	}
	want := "#EXTM3U\n#EXTINF:3,Beta\n" + gone2 + "\n#EXTINF:120,X - Alpha\n" + gone1 + "\n"
	if string(data) != want {
		t.Fatalf("m3u = %q, want %q", string(data), want)
	}
	// Title sort reverses the order; query filter narrows to one track.
	out.Reset()
	byTitle := filepath.Join(dir, "title.m3u")
	if code := runMissingFilesExport(st, byTitle, "", "title", 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 2 tracks to "+byTitle+"\n" {
		t.Fatalf("title: code=%d out=%q", code, out.String())
	}
	if data, _ := os.ReadFile(byTitle); strings.Index(string(data), gone1) > strings.Index(string(data), gone2) {
		t.Fatalf("title order wrong: %q", string(data))
	}
	out.Reset()
	filtered := filepath.Join(dir, "alpha.m3u")
	if code := runMissingFilesExport(st, filtered, "alpha", "", 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 1 tracks to "+filtered+"\n" {
		t.Fatalf("filtered: code=%d out=%q", code, out.String())
	}
	if data, _ := os.ReadFile(filtered); !strings.Contains(string(data), gone1) || strings.Contains(string(data), gone2) {
		t.Fatalf("filtered m3u = %q", string(data))
	}
	// Limit 1 keeps only the first sorted missing track.
	out.Reset()
	limited := filepath.Join(dir, "one.m3u")
	if code := runMissingFilesExport(st, limited, "", "", 1, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 1 tracks to "+limited+"\n" {
		t.Fatalf("limit: code=%d out=%q", code, out.String())
	}
	// CSV writes the shared header.
	out.Reset()
	csvPath := filepath.Join(dir, "missing.csv")
	if code := runMissingFilesExport(st, csvPath, "", "", 0, false, true, false, &out, &errOut); code != 0 {
		t.Fatalf("csv: code=%d err=%q", code, errOut.String())
	}
	if data, _ := os.ReadFile(csvPath); !strings.HasPrefix(string(data), tracksCSVHeader+"\n") || strings.Count(string(data), "\n") != 3 {
		t.Fatalf("csv = %q", string(data))
	}
	// Absolute paths still resolve for missing files.
	out.Reset()
	abs := filepath.Join(dir, "abs.m3u")
	if code := runMissingFilesExport(st, abs, "", "", 0, true, false, false, &out, &errOut); code != 0 {
		t.Fatalf("absolute: code=%d err=%q", code, errOut.String())
	}
	if data, _ := os.ReadFile(abs); !strings.Contains(string(data), gone1) {
		t.Fatalf("absolute m3u = %q", string(data))
	}
	// Empty missing list writes a header-only file.
	empty, err := store.Open(filepath.Join(t.TempDir(), "no-missing.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = empty.Close() }()
	out.Reset()
	emptyPath := filepath.Join(dir, "empty.m3u")
	if code := runMissingFilesExport(empty, emptyPath, "", "", 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 0 tracks to "+emptyPath+"\n" {
		t.Fatalf("empty: code=%d out=%q", code, out.String())
	}
	if data, _ := os.ReadFile(emptyPath); string(data) != "#EXTM3U\n" {
		t.Fatalf("empty m3u = %q", string(data))
	}
}
