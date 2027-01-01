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

func TestParseArgsListFilters(t *testing.T) {
	var out, errOut bytes.Buffer
	accept := [][]string{
		{"--missing-files", "--query", "s:X", "--sort-by", "title", "--limit", "1"},
		{"--missing-files-json", "--query", "s:X", "--sort-by", "title", "--limit", "2"},
		{"--list-settings", "--query", "lyric", "--sort-by", "key", "--limit", "1"},
		{"--list-settings-json", "--query", "vol", "--sort-by", "value", "--limit", "2"},
	}
	for _, args := range accept {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	reject := [][]string{
		{"--missing-files", "--sort-by", "genre"},
		{"--missing-files", "--limit", "0"},
		{"--missing-files", "--query", " "},
		{"--list-settings", "--sort-by", "tracks"},
		{"--list-settings", "--limit", "-1"},
		{"--list-settings", "--query", " "},
		{"--list-settings-json", "--sort-by", "title"},
	}
	for _, args := range reject {
		var o, e bytes.Buffer
		if got := parseArgsFull(args, &o, &e); got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: code=%d stderr=%q", args, got.code, e.String())
		}
	}
}

func TestRunListFiltersMissingAndSettings(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	dir := t.TempDir()
	present := filepath.Join(dir, "present.mp3")
	if err := os.WriteFile(present, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	// fresh library: a & b are missing files with different artists/titles;
	// c exists.
	empty, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = empty.Close() })
	tracks := []library.Track{
		{ID: "a", Path: filepath.Join(dir, "a.mp3"), Title: "Alpha", Artist: "X", Album: "M", FileFormat: "MP3"},
		{ID: "b", Path: filepath.Join(dir, "b.mp3"), Title: "Beta", Artist: "Y", Album: "M", FileFormat: "FLAC"},
		{ID: "c", Path: present, Title: "Gamma", Artist: "X", Album: "M", FileFormat: "MP3"},
	}
	for i := range tracks {
		if err := empty.UpsertTrack(tracks[i], int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	if code := runMissingFiles(empty, "s:X", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("missing query code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "X\tAlpha\t"+filepath.Join(dir, "a.mp3")+"\n1 missing files\n" {
		t.Fatalf("missing query out=%q", out.String())
	}
	out.Reset()
	if code := runMissingFiles(empty, "", "title", 1, &out, &errOut); code != 0 {
		t.Fatalf("missing sort limit code=%d", code)
	}
	if !strings.HasSuffix(out.String(), "1 missing files\n") || !strings.Contains(out.String(), "\tAlpha\t") {
		t.Fatalf("missing sort limit out=%q", out.String())
	}
	out.Reset()
	if code := runMissingFilesJSON(empty, "s:X", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("missing json code=%d", code)
	}
	if !strings.Contains(out.String(), `"Alpha"`) || strings.Contains(out.String(), `"Beta"`) {
		t.Fatalf("missing json out=%q", out.String())
	}

	// Settings filtering/sort/limit.
	if code := runSetSettings(st, []string{"volume=0.8", "language=zh", "lyrics_online=1"}, false, &out, &errOut); code != 0 {
		t.Fatalf("set settings code=%d", code)
	}
	out.Reset()
	if code := runListSettings(st, "lyric", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("settings query code=%d", code)
	}
	if out.String() != "lyrics_online\t1\n" {
		t.Fatalf("settings query out=%q", out.String())
	}
	out.Reset()
	if code := runListSettings(st, "", "value", 2, &out, &errOut); code != 0 {
		t.Fatalf("settings sort limit code=%d", code)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "volume\t0.8") || !strings.HasPrefix(lines[1], "lyrics_online\t1") {
		t.Fatalf("settings sort limit lines=%v", lines)
	}
	out.Reset()
	if code := runListSettingsJSON(st, "language", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("settings json code=%d", code)
	}
	if !strings.Contains(out.String(), `"language": "zh"`) || strings.Contains(out.String(), "volume") {
		t.Fatalf("settings json out=%q", out.String())
	}
	// Quoted phrase and field prefix share the track-search token rules.
	if code := runSetSettings(st, []string{`music_dir=/tmp/Night Drive`}, false, &out, &errOut); code != 0 {
		t.Fatalf("set music dir code=%d", code)
	}
	for _, q := range []string{`"night drive"`, "s:drive", `s:"night drive"`, "s:night", "t:music_dir night"} {
		out.Reset()
		if code := runListSettings(st, q, "", 0, &out, &errOut); code != 0 || !strings.Contains(out.String(), "music_dir\t/tmp/Night Drive\n") {
			t.Fatalf("query %q: code=%d out=%q", q, code, out.String())
		}
	}
	out.Reset()
	if code := runListSettings(st, `"drive night"`, "", 0, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "" {
		t.Fatalf("reversed phrase should not match: code=%d out=%q", code, out.String())
	}
}
