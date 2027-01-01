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

func TestParseArgsExportM3UExtended(t *testing.T) {
	accept := [][]string{
		{"--export-playlist", "Road", "--absolute"},
		{"--export-playlist", "Road", "--query", "t:alpha"},
		{"--export-playlist", "Road", "--export-out", "out.m3u", "--query", "x", "--absolute"},
		{"--search", "x", "--export-out", "out.m3u", "--absolute"},
		{"--history", "--export-out", "h.m3u", "--absolute"},
		{"--top-played", "--export-out", "t.m3u", "--absolute"},
		{"--export-queue", "q.m3u", "--absolute"},
		{"--export-all-playlists", "--export-dir", "d", "--absolute"},
	}
	for _, args := range accept {
		var out, errOut bytes.Buffer
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--export-playlist", "Road", "--query", "t:alpha", "--absolute"}, &out, &errOut)
	if cli.exportQuery != "t:alpha" || !cli.absoluteExport {
		t.Fatalf("unexpected fields: %+v", cli)
	}

	reject := [][]string{
		{"--absolute"},
		{"--stats", "--absolute"},
		{"--queue-tracks", "--absolute"},
		{"--playlist-add", "Road", "--track", "x", "--absolute"},
		{"--search", "x", "--absolute"},
		{"--history", "--absolute", "--export-out", " "},
		{"--history", "--absolute"},
		{"--export-playlist", "Road", "--query", " "},
		{"--stats", "--query", "x"},
		{"--session", "--query", "x"},
		{"--playlist-add-search", "Road"},
		{"--export-playlist", "Road", "--query", "x", "--export-queue", "q.m3u"},
	}
	for _, args := range reject {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunExportPlaylistQueryFilter(t *testing.T) {
	st, pl := seedPlaylistCLIStore(t)
	for _, id := range []string{"a", "b"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, 0); err != nil {
			t.Fatal(err)
		}
	}
	outPath := filepath.Join(t.TempDir(), "road.m3u")
	var out, errOut bytes.Buffer
	if code := runExportPlaylist(st, "Road", outPath, "t:alpha", "", 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr=%q", code, errOut.String())
	}
	if out.String() != "Exported 1 tracks to "+outPath+"\n" {
		t.Fatalf("stdout = %q", out.String())
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "/m/a.mp3") || strings.Contains(string(data), "/m/b.mp3") {
		t.Fatalf("m3u = %q", data)
	}

	empty := filepath.Join(t.TempDir(), "none.m3u")
	out.Reset()
	if code := runExportPlaylist(st, "Road", empty, "t:nope", "", 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr=%q", code, errOut.String())
	}
	if out.String() != "Exported 0 tracks to "+empty+"\n" {
		t.Fatalf("stdout = %q", out.String())
	}
	data, err = os.ReadFile(empty)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "#EXTM3U\n" {
		t.Fatalf("empty m3u = %q", data)
	}

	// A blank query keeps every track.
	all := filepath.Join(t.TempDir(), "all.m3u")
	out.Reset()
	if code := runExportPlaylist(st, "Road", all, " ", "", 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr=%q", code, errOut.String())
	}
	if out.String() != "Exported 2 tracks to "+all+"\n" {
		t.Fatalf("stdout = %q", out.String())
	}
}

func seedRelativeExportStore(t *testing.T) (*store.Store, store.Playlist) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "rel.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	for i, tr := range []library.Track{
		{ID: "r1", Path: "music/a.mp3", Title: "Alpha", Artist: "X"},
		{ID: "r2", Path: "music/b.mp3", Title: "Beta", Artist: "Y"},
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Rel")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"r1", "r2"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, 0); err != nil {
			t.Fatal(err)
		}
	}
	return st, pl
}

func TestAbsoluteExportAcrossModes(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	wantA := filepath.Join(wd, "music/a.mp3")
	st, _ := seedRelativeExportStore(t)

	readExport := func(t *testing.T, run func(outPath string, absolute bool, out *bytes.Buffer, errOut *bytes.Buffer) int) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "out.m3u")
		var out, errOut bytes.Buffer
		if code := run(path, true, &out, &errOut); code != 0 {
			t.Fatalf("code = %d stderr=%q", code, errOut.String())
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}

	cases := []struct {
		name string
		run  func(outPath string, absolute bool, out *bytes.Buffer, errOut *bytes.Buffer) int
	}{
		{"playlist", func(p string, abs bool, o, e *bytes.Buffer) int {
			return runExportPlaylist(st, "Rel", p, "", "", 0, abs, false, false, o, e)
		}},
		{"search", func(p string, abs bool, o, e *bytes.Buffer) int {
			return runSearchExport(st, "t:alpha", p, abs, false, "", 0, false, o, e)
		}},
		{"queue", func(p string, abs bool, o, e *bytes.Buffer) int {
			return runExportQueue(st, p, "", abs, false, "", 0, false, o, e)
		}},
		{"history", func(p string, abs bool, o, e *bytes.Buffer) int {
			return runHistory(st, p, "", "", 0, 0, abs, false, false, o, e)
		}},
		{"top played", func(p string, abs bool, o, e *bytes.Buffer) int {
			return runTopPlayed(st, p, "", "", 0, 0, abs, false, false, o, e)
		}},
	}
	if err := st.SetSetting(store.KeyQueueIDs, `["r1","r2"]`); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlay("r1"); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		data := readExport(t, tc.run)
		if !strings.Contains(data, wantA) {
			t.Fatalf("%s: expected absolute path %q in %q", tc.name, wantA, data)
		}
		if strings.Contains(data, "\nmusic/a.mp3\n") {
			t.Fatalf("%s: relative path leaked into %q", tc.name, data)
		}
	}

	// Export all playlists with --absolute.
	dir := t.TempDir()
	var out, errOut bytes.Buffer
	if code := runExportAllPlaylists(st, dir, "", "", 0, true, false, false, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr=%q", code, errOut.String())
	}
	data, err := os.ReadFile(filepath.Join(dir, "Rel.m3u"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), wantA) || strings.Contains(string(data), "\nmusic/a.mp3\n") {
		t.Fatalf("batch export absolute m3u = %q", data)
	}

	// The stored track path is untouched.
	tracks, err := st.AllTracks()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, tr := range tracks {
		if tr.ID == "r1" {
			found = tr.Path == "music/a.mp3"
		}
	}
	if !found {
		t.Fatalf("stored path was modified: %+v", tracks)
	}
}

func TestExportRelativeWithoutAbsoluteKeepsRelativePath(t *testing.T) {
	st, _ := seedRelativeExportStore(t)
	path := filepath.Join(t.TempDir(), "rel.m3u")
	var out, errOut bytes.Buffer
	if code := runExportPlaylist(st, "Rel", path, "", "", 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr=%q", code, errOut.String())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "\nmusic/a.mp3\n") {
		t.Fatalf("m3u = %q", data)
	}
}

func TestAbsoluteTrackPathsEmptyAndUnchanged(t *testing.T) {
	in := []library.Track{{ID: "a", Path: ""}, {ID: "b", Path: "  "}, {ID: "c", Path: "rel/x.mp3"}}
	got := absoluteTrackPaths(in)
	if got[0].Path != "" || got[1].Path != "  " {
		t.Fatalf("blank paths changed: %+v", got)
	}
	if !filepath.IsAbs(got[2].Path) || filepath.Base(got[2].Path) != "x.mp3" {
		t.Fatalf("relative path not resolved: %q", got[2].Path)
	}
	if in[2].Path != "rel/x.mp3" {
		t.Fatalf("input modified: %q", in[2].Path)
	}
}
