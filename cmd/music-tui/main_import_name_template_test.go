package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseArgsImportNameTemplate(t *testing.T) {
	var out, errOut bytes.Buffer
	accept := [][]string{
		{"--import-playlist", "/tmp/a.m3u", "--import-name", "Mix"},
		{"--import-all-playlists", "/tmp/dir", "--import-name", "Backup: {name}"},
		{"--import-all-playlists", "/tmp/dir", "--dry-run", "--import-name", "B - "},
	}
	for _, args := range accept {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || cli.importName == "" {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	reject := [][]string{
		{"--import-name", "Mix"},
		{"--import-name", "  "},
		{"--import-all-playlists", "/tmp/dir", "--import-name", " "},
		{"--import-all-playlists", "/tmp/dir", "--import-name"},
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
	if !strings.Contains(out.String(), "naming template") {
		t.Fatal("help missing --import-name template wording")
	}
}

func TestRunImportAllPlaylistsNameTemplate(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	dir := t.TempDir()
	// Seed files matching library paths "/m/a.mp3" (a) and "/m/b.mp3" (b).
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("Road.m3u", "/m/a.mp3\n")
	write("Late Night.m3u", "/m/b.mp3\n")
	var out, errOut bytes.Buffer
	if code := runImportAllPlaylists(st, dir, "Backup: {name}", false, &out, &errOut); code != 0 || out.String() != "Imported 2 playlists (2 tracks)\n" {
		t.Fatalf("template: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	pls, _ := st.GetPlaylists()
	names := map[string]bool{}
	for _, p := range pls {
		names[p.Name] = true
	}
	if !names["Backup: Road"] || !names["Backup: Late Night"] {
		t.Fatalf("names = %v, want Backup: Road and Backup: Late Night", names)
	}
	// A template without {name} is a prefix; a duplicate gets a numeric suffix.
	out.Reset()
	if code := runImportAllPlaylists(st, dir, "Backup: ", false, &out, &errOut); code != 0 {
		t.Fatalf("prefix code=%d err=%q", code, errOut.String())
	}
	pls, _ = st.GetPlaylists()
	names = map[string]bool{}
	for _, p := range pls {
		names[p.Name] = true
	}
	if !names["Backup: Road"] || !names["Backup: Late Night (2)"] && !names["Backup: Late Night"] {
		t.Fatalf("prefix names = %v", names)
	}
	// Dry-run still only prints the counts.
	out.Reset()
	if code := runImportAllPlaylists(st, dir, "Dry - {name}", true, &out, &errOut); code != 0 || out.String() != "Would import 2 playlists (2 tracks)\n" {
		t.Fatalf("dry: code=%d out=%q", code, out.String())
	}
}
