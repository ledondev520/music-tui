package library

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParseM3UReaderWithTitlesAndFileURI(t *testing.T) {
	src := "#EXTM3U\n" +
		"#EXTINF:120,Miles Davis - So What\n" +
		"file:///music/a%20b.mp3\n" +
		"#EXTINF:180,Blue in Green\r\n" +
		"/music/c.mp3\n" +
		"#EXTINF:180,Blue in Green\n" +
		"#EXTINF:10,\n" +
		"file:///music/a%20b.mp3\n"
	paths, titles, err := ParseM3UReaderWithTitles(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	wantPaths := []string{"/music/a b.mp3", "/music/c.mp3"}
	if !reflect.DeepEqual(paths, wantPaths) {
		t.Fatalf("paths = %q, want %q", paths, wantPaths)
	}
	wantTitles := []string{"Miles Davis - So What", "Blue in Green"}
	if !reflect.DeepEqual(titles, wantTitles) {
		t.Fatalf("titles = %q, want %q", titles, wantTitles)
	}
	if got, err := ParseM3UReader(strings.NewReader(src)); err != nil || !reflect.DeepEqual(got, wantPaths) {
		t.Fatalf("ParseM3UReader = %q, %v", got, err)
	}
}

func TestResolveTrackListFileTitleFallback(t *testing.T) {
	dir := t.TempDir()
	tracks := []Track{
		{ID: "a", Title: "Alpha", Artist: "Y", Path: filepath.Join(dir, "a.mp3")},
		{ID: "b", Title: "Beta", Artist: "X", Path: filepath.Join(dir, "b.flac")},
		{ID: "c", Title: "Alpha", Artist: "Z", Path: filepath.Join(dir, "c.mp3")},
	}
	titleOnly := filepath.Join(dir, "t.m3u")
	if err := os.WriteFile(titleOnly, []byte("#EXTM3U\n#EXTINF:1,X - Beta\n#EXTINF:1,alpha\n#EXTINF:1,Nobody - Gone\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	paths, missing, err := ResolveTrackListFile(titleOnly, tracks)
	if err != nil {
		t.Fatal(err)
	}
	// "alpha" matches display titles of both "a" and "c"; first in order wins.
	want := []string{tracks[1].Path, tracks[0].Path}
	if !reflect.DeepEqual(paths, want) {
		t.Fatalf("paths = %q, want %q", paths, want)
	}
	if !reflect.DeepEqual(missing, []string{"Nobody - Gone"}) {
		t.Fatalf("missing = %q", missing)
	}
	// A file with path lines uses them and ignores titles.
	withPath := filepath.Join(dir, "p.m3u")
	if err := os.WriteFile(withPath, []byte("#EXTM3U\n#EXTINF:1,X - Beta\nb.flac\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	paths, missing, err = ResolveTrackListFile(withPath, tracks)
	if err != nil || len(missing) != 0 || !reflect.DeepEqual(paths, []string{tracks[1].Path}) {
		t.Fatalf("with path: %q %q %v", paths, missing, err)
	}
	// A CSV file is parsed by path only.
	csvPath := filepath.Join(dir, "l.csv")
	if err := os.WriteFile(csvPath, []byte("title,path\nBeta,"+tracks[1].Path+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	paths, missing, err = ResolveTrackListFile(csvPath, tracks)
	if err != nil || len(missing) != 0 || !reflect.DeepEqual(paths, []string{tracks[1].Path}) {
		t.Fatalf("csv: %q %q %v", paths, missing, err)
	}
}
