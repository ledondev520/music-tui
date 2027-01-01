package library

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseCSVReader(t *testing.T) {
	// Header with path column, quoted comma and relative resolution.
	dir := t.TempDir()
	csvPath := filepath.Join(dir, "mix.csv")
	body := "artist,title,album,path\nMiles,\"So, What\",Kind,rel/a.mp3\nBill,Alpha,Portrait,/abs/b.flac\nDup,Alpha,Portrait,rel/a.mp3\n\n"
	if err := os.WriteFile(csvPath, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	paths, err := ParseCSV(csvPath)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join(dir, "rel", "a.mp3"), "/abs/b.flac"}
	if strings.Join(paths, "|") != strings.Join(want, "|") {
		t.Fatalf("paths = %v want %v", paths, want)
	}
	// Headerless rows take the last column.
	paths, err = ParseCSVReader(strings.NewReader("a,b,/m/x.mp3\n\"c,d\",e,http://stream/y\n"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(paths, "|") != "/m/x.mp3|http://stream/y" {
		t.Fatalf("headerless = %v", paths)
	}
	// Path column not last.
	paths, err = ParseCSVReader(strings.NewReader("path,artist\n/m/z.mp3,Z\n"))
	if err != nil || len(paths) != 1 || paths[0] != "/m/z.mp3" {
		t.Fatalf("path col = %v err=%v", paths, err)
	}
	// Malformed CSV errors.
	if _, err := ParseCSVReader(strings.NewReader("a,\"unterminated\n")); err == nil {
		t.Fatal("expected error for malformed csv")
	}
	// ParseTrackListFile falls back to M3U for other extensions.
	m3uPath := filepath.Join(dir, "list.m3u")
	if err := os.WriteFile(m3uPath, []byte("#EXTM3U\nrel/z.mp3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	paths, err = ParseTrackListFile(m3uPath)
	if err != nil || len(paths) != 1 || !strings.HasSuffix(paths[0], filepath.Join("rel", "z.mp3")) {
		t.Fatalf("m3u = %v err=%v", paths, err)
	}
}
