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

func lyricsOffsetSearchStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "los.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	dir := t.TempDir()
	for i, spec := range []struct{ id, title, genre string }{
		{"a", "Alpha", "Jazz"},
		{"b", "Bravo", "Jazz"},
		{"c", "Charlie", "Rock"},
	} {
		p := filepath.Join(dir, spec.id+".mp3")
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := st.UpsertTrack(library.Track{ID: spec.id, Path: p, Title: spec.title, Genre: spec.genre}, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	return st
}

func TestParseArgsLyricsOffsetSearch(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--lyrics-offset-search", "g:Jazz", "--offset-ms", "500"},
		{"--lyrics-offset-search", "g:Jazz", "--offset-ms", "-500", "--dry-run"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || cli.lyricsOffsetSearch != "g:Jazz" {
			t.Fatalf("%v: cli=%+v stderr=%q", args, cli, errOut.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--lyrics-offset-search") {
		t.Fatal("help missing --lyrics-offset-search")
	}
	for _, args := range [][]string{
		{"--lyrics-offset-search"},
		{"--lyrics-offset-search", "  "},
		{"--lyrics-offset-search", "g:Jazz"},
		{"--lyrics-offset-search", "g:Jazz", "--offset-ms", "0", "--lyrics-offset", "/m/a.mp3"},
		{"--lyrics-offset-search", "g:Jazz", "--offset-ms", "0", "--stats"},
		{"--lyrics-offset-search", "g:Jazz", "--offset-ms", "0", "--clear-lyrics-offsets"},
		{"--offset-ms", "10"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunLyricsOffsetSearch(t *testing.T) {
	st := lyricsOffsetSearchStore(t)
	var out, errOut bytes.Buffer
	if code := runLyricsOffsetSearch(st, "g:Jazz", 500, true, &out, &errOut); code != 0 || out.String() != "Would set lyrics offset for 2 tracks to +0.5s\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if got := savedLyricsOffsetMs(st, "a"); got != 0 {
		t.Fatalf("dry wrote offset %d", got)
	}
	out.Reset()
	if code := runLyricsOffsetSearch(st, "g:Jazz", 500, false, &out, &errOut); code != 0 || out.String() != "Set lyrics offset for 2 tracks to +0.5s\n" {
		t.Fatalf("set: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if got := savedLyricsOffsetMs(st, "a"); got != 500 {
		t.Fatalf("a offset = %d, want 500", got)
	}
	if got := savedLyricsOffsetMs(st, "b"); got != 500 {
		t.Fatalf("b offset = %d, want 500", got)
	}
	if got := savedLyricsOffsetMs(st, "c"); got != 0 {
		t.Fatalf("c offset = %d, want 0 (no match)", got)
	}
	// Clamp beyond ±30000 and negation query.
	out.Reset()
	if code := runLyricsOffsetSearch(st, "g:Jazz -t:Alpha", -99999, false, &out, &errOut); code != 0 || out.String() != "Set lyrics offset for 1 tracks to -30.0s\n" {
		t.Fatalf("clamp: code=%d out=%q", code, out.String())
	}
	if got := savedLyricsOffsetMs(st, "a"); got != 500 {
		t.Fatalf("a offset overwritten = %d, want 500", got)
	}
	if got := savedLyricsOffsetMs(st, "b"); got != -30000 {
		t.Fatalf("b offset = %d, want -30000", got)
	}
	// No matches prints 0.
	out.Reset()
	if code := runLyricsOffsetSearch(st, "zzz-nothing", 100, false, &out, &errOut); code != 0 || out.String() != "Set lyrics offset for 0 tracks to +0.1s\n" {
		t.Fatalf("none: code=%d out=%q", code, out.String())
	}
}
