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

func TestParseArgsLyricsExport(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, tc := range []struct {
		args []string
		get  func(cliArgs) string
	}{
		{[]string{"--lyrics-export", "/m/a.mp3"}, func(c cliArgs) string { return c.lyricsExport }},
		{[]string{"--lyrics-export-json", "/m/a.mp3"}, func(c cliArgs) string { return c.lyricsExportJSON }},
	} {
		cli := parseArgsFull(tc.args, &out, &errOut)
		if !cli.run || cli.code != 0 || tc.get(cli) != "/m/a.mp3" {
			t.Fatalf("%v: cli = %+v", tc.args, cli)
		}
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--lyrics-export ", "--lyrics-export-json"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %q", want)
		}
	}
	for _, args := range [][]string{
		{"--lyrics-export", ""},
		{"--lyrics-export", " "},
		{"--lyrics-export-json", " "},
		{"--lyrics-export", "/m/a.mp3", "--lyrics-export-json", "/m/a.mp3"},
		{"--lyrics-export", "/m/a.mp3", "--stats"},
		{"--lyrics-export-json", "/m/a.mp3", "--track-info", "/m/a.mp3"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func seedLyricsExportDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	audio := filepath.Join(dir, "song.mp3")
	if err := os.WriteFile(audio, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	return audio
}

func TestRunLyricsExportSyncedTextAndJSON(t *testing.T) {
	audio := seedLyricsExportDir(t)
	lrc := "[00:01.50]First\n[01:02.00]Second\n[00:03.05]<00:03.05>Third\n[ti:Ignored]\n"
	if err := os.WriteFile(filepath.Join(filepath.Dir(audio), "song.lrc"), []byte(lrc), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(filepath.Join(t.TempDir(), "lyr.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.UpsertTrack(library.Track{ID: "a", Path: audio, Title: "Song", AlbumArtist: "Comp"}, 1); err != nil {
		t.Fatal(err)
	}

	var out, errOut bytes.Buffer
	if code := runLyricsExport(st, audio, false, &out, &errOut); code != 0 {
		t.Fatalf("text code=%d stderr=%q", code, errOut.String())
	}
	want := "[00:01.50] First\n[00:03.05] Third\n[01:02.00] Second\n3 lines\n"
	if out.String() != want {
		t.Fatalf("text out = %q, want %q", out.String(), want)
	}

	out.Reset()
	if code := runLyricsExport(st, audio, true, &out, &errOut); code != 0 {
		t.Fatalf("json code=%d stderr=%q", code, errOut.String())
	}
	var got lyricsExportJSON
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if got.ID != "a" || got.Title != "Song" || got.Artist != "Comp" || got.Path != audio || !got.Synced {
		t.Fatalf("json header = %+v", got)
	}
	if len(got.Lines) != 3 || got.Lines[0].TimeMS != 1500 || got.Lines[0].Text != "First" || got.Lines[2].Text != "Second" {
		t.Fatalf("json lines = %+v", got.Lines)
	}
}

func TestRunLyricsExportPlainAndNone(t *testing.T) {
	audio := seedLyricsExportDir(t)
	st, err := store.Open(filepath.Join(t.TempDir(), "lyr.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.UpsertTrack(library.Track{ID: "a", Path: audio, Title: "Song", Artist: "X"}, 1); err != nil {
		t.Fatal(err)
	}

	// No lyrics: text prints only the summary, JSON prints empty lines.
	var out, errOut bytes.Buffer
	if code := runLyricsExport(st, audio, false, &out, &errOut); code != 0 || out.String() != "0 lines\n" {
		t.Fatalf("none text code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runLyricsExport(st, audio, true, &out, &errOut); code != 0 {
		t.Fatalf("none json code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), `"synced": false`) || !strings.Contains(out.String(), `"lines": []`) {
		t.Fatalf("none JSON = %q", out.String())
	}

	// Plain-text .lrc: no timestamps, lines printed verbatim.
	if err := os.WriteFile(filepath.Join(filepath.Dir(audio), "song.lrc"), []byte("Plain one\nPlain two\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runLyricsExport(st, audio, false, &out, &errOut); code != 0 || out.String() != "Plain one\nPlain two\n2 lines\n" {
		t.Fatalf("plain code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runLyricsExport(st, audio, true, &out, &errOut); code != 0 {
		t.Fatalf("plain json code=%d stderr=%q", code, errOut.String())
	}
	var got lyricsExportJSON
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Synced || len(got.Lines) != 2 || got.Lines[0].Text != "Plain one" || got.Lines[0].TimeMS != 0 {
		t.Fatalf("plain json = %+v", got)
	}
}

func TestRunLyricsExportSRTPriorityAndErrors(t *testing.T) {
	// .srt sibling is used when no .lrc exists.
	audio := seedLyricsExportDir(t)
	srt := "1\n00:00:02,000 --> 00:00:04,000\nSRT line\n"
	if err := os.WriteFile(filepath.Join(filepath.Dir(audio), "song.srt"), []byte(srt), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(filepath.Join(t.TempDir(), "lyr.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.UpsertTrack(library.Track{ID: "a", Path: audio, Title: "Song"}, 1); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runLyricsExport(st, audio, false, &out, &errOut); code != 0 || out.String() != "[00:02.00] SRT line\n1 lines\n" {
		t.Fatalf("srt code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}

	// Unknown path exits 1.
	out.Reset()
	errOut.Reset()
	if code := runLyricsExport(st, "/m/missing.mp3", false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing code=%d stderr=%q", code, errOut.String())
	}

	// Unreadable lyrics file (a directory at the .lrc path) exits 1 with error.
	if err := os.Mkdir(filepath.Join(filepath.Dir(audio), "song.lrc"), 0o755); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errOut.Reset()
	if code := runLyricsExport(st, audio, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("unreadable lyrics code=%d stderr=%q", code, errOut.String())
	}
}

func TestFormatLyricsTimestamp(t *testing.T) {
	cases := []struct {
		d    time.Duration
		want string
	}{
		{0, "00:00.00"},
		{-5 * time.Second, "00:00.00"},
		{1500 * time.Millisecond, "00:01.50"},
		{62 * time.Second, "01:02.00"},
		{3*time.Minute + 4*time.Second + 5*time.Millisecond, "03:04.00"},
		{3*time.Minute + 4*time.Second + 540*time.Millisecond, "03:04.54"},
	}
	for _, tc := range cases {
		if got := formatLyricsTimestamp(tc.d); got != tc.want {
			t.Errorf("formatLyricsTimestamp(%v) = %q, want %q", tc.d, got, tc.want)
		}
	}
}
