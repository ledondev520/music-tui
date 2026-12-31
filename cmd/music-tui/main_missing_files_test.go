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

func TestParseArgsMissingFiles(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--missing-files"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.missingFiles || cli.missingFilesJSON {
		t.Fatalf("cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--missing-files-json"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.missingFilesJSON || cli.missingFiles {
		t.Fatalf("json cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--missing-files ", "--missing-files-json"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %q", want)
		}
	}
	for _, args := range [][]string{
		{"--missing-files", "--missing-files-json"},
		{"--missing-files", "--stats"},
		{"--missing-files-json", "--duplicate-report"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunMissingFilesTextAndJSON(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "missing.db"))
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
	tracks := []library.Track{
		{ID: "ok", Path: present, Title: "Present", Artist: "Y"},
		{ID: "m1", Path: gone1, Title: "Alpha", Artist: "X", Album: "Old\nRec", Duration: 2 * time.Minute},
		{ID: "m2", Path: gone2, Title: "Beta", AlbumArtist: "Comp Artist", FileFormat: "FLAC", Duration: 3 * time.Second},
		{ID: "empty", Path: "", Title: "NoPath"},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	if code := runMissingFiles(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("text code=%d stderr=%q", code, errOut.String())
	}
	// Library default order: Comp Artist sorts before X.
	want := "Comp Artist\tBeta\t" + gone2 + "\nX\tAlpha\t" + gone1 + "\n2 missing files\n"
	if out.String() != want {
		t.Fatalf("text out = %q, want %q", out.String(), want)
	}
	out.Reset()
	if code := runMissingFilesJSON(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("json code=%d stderr=%q", code, errOut.String())
	}
	var got []missingFileJSON
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if len(got) != 2 {
		t.Fatalf("json = %+v, want 2 entries", got)
	}
	if got[0].ID != "m2" || got[0].Artist != "Comp Artist" || got[0].Format != "FLAC" || got[0].Duration != 3000 {
		t.Fatalf("entry 0 = %+v", got[0])
	}
	if got[1].ID != "m1" || got[1].Artist != "X" || got[1].Title != "Alpha" || got[1].Album != "Old Rec" ||
		got[1].Path != gone1 || got[1].Format != "MP3" || got[1].Duration != 120000 {
		t.Fatalf("entry 1 = %+v", got[1])
	}
	// Removing the remaining present file and clearing missing paths.
	if err := os.Remove(present); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runMissingFiles(st, "", "", 0, &out, &errOut); code != 0 || !strings.HasSuffix(out.String(), "3 missing files\n") {
		t.Fatalf("after remove: code=%d out=%q", code, out.String())
	}
}

func TestRunMissingFilesEmptyAndAllPresent(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "empty-missing.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	var out, errOut bytes.Buffer
	if code := runMissingFiles(st, "", "", 0, &out, &errOut); code != 0 || out.String() != "0 missing files\n" {
		t.Fatalf("empty text code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := runMissingFilesJSON(st, "", "", 0, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("empty json code=%d out=%q", code, out.String())
	}
	present := filepath.Join(t.TempDir(), "ok.mp3")
	if err := os.WriteFile(present, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertTrack(library.Track{ID: "ok", Path: present, Title: "Ok"}, 1); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runMissingFiles(st, "", "", 0, &out, &errOut); code != 0 || out.String() != "0 missing files\n" {
		t.Fatalf("present text code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := runMissingFilesJSON(st, "", "", 0, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("present json code=%d out=%q", code, out.String())
	}
}

func TestRunMissingFilesClosedStoreError(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "closed-missing.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	for name, fn := range map[string]func(*store.Store, *bytes.Buffer, *bytes.Buffer) int{
		"text": func(s *store.Store, o, e *bytes.Buffer) int { return runMissingFiles(s, "", "", 0, o, e) },
		"json": func(s *store.Store, o, e *bytes.Buffer) int { return runMissingFilesJSON(s, "", "", 0, o, e) },
	} {
		var out, errOut bytes.Buffer
		if code := fn(st, &out, &errOut); code != 1 || errOut.Len() == 0 || out.Len() != 0 {
			t.Fatalf("%s: code=%d out=%q err=%q", name, code, out.String(), errOut.String())
		}
	}
}
