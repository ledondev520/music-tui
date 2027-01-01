package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func TestParseArgsLyricsCacheInfo(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--lyrics-cache-info"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.lyricsCacheInfo {
		t.Fatalf("cli = %+v stderr=%q", cli, errOut.String())
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--lyrics-cache-info") {
		t.Fatal("help missing --lyrics-cache-info")
	}
	for _, args := range [][]string{
		{"--lyrics-cache-info", "--dry-run"},
		{"--lyrics-cache-info", "--stats"},
		{"--lyrics-cache-info", "--clear-lyrics-cache"},
		{"--lyrics-cache-info", "--cover-cache-info"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunLyricsCacheInfo(t *testing.T) {
	st := openTestStore(t)
	cacheBase := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cacheBase)
	dir, err := store.LyricsCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runLyricsCacheInfo(st, &out, &errOut); code != 0 || out.String() != "Lyrics cache: 0 files, 0 B\n" {
		t.Fatalf("empty: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	for _, name := range []string{"a.json", "b.json"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte{1}, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// Non-json stray files still count toward the directory size, matching
	// --clear-lyrics-cache which removes them as well.
	if err := os.WriteFile(filepath.Join(dir, ".cache-1.tmp"), []byte{1}, 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runLyricsCacheInfo(st, &out, &errOut); code != 0 || out.String() != "Lyrics cache: 2 files, 3 B\n" {
		t.Fatalf("filled: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
}
