package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestParseArgsExportDryRun(t *testing.T) {
	var out, errOut bytes.Buffer
	accept := [][]string{
		{"--export-playlist", "Road", "--export-out", "/tmp/r.m3u", "--dry-run"},
		{"--export-playlist", "Road", "--limit", "2", "--dry-run"},
		{"--export-queue", "/tmp/q.m3u", "--dry-run"},
		{"--export-all-playlists", "--export-dir", "/tmp/d", "--dry-run"},
		{"--search", "x", "--export-out", "/tmp/s.m3u", "--dry-run"},
		{"--list-tracks", "--export-out", "/tmp/l.m3u", "--dry-run"},
		{"--history", "--export-out", "/tmp/h.m3u", "--dry-run"},
		{"--top-played", "--export-out", "/tmp/t.m3u", "--dry-run"},
	}
	for _, args := range accept {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || !cli.dryRun {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--dry-run"},
		{"--stats", "--dry-run"},
		{"--list-tracks", "--dry-run"},
		{"--history", "--dry-run"},
		{"--top-played", "--dry-run"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunExportDryRunPreviewsDoNotWrite(t *testing.T) {
	st, road := seedPlaylistCLIStore(t)
	for i, id := range []string{"a", "b", "c"} {
		if err := st.AddTrackToPlaylist(road.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	if err := saveQueueIDs(st, []string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlay("a"); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "road.m3u")
	var out, errOut bytes.Buffer
	if code := runExportPlaylist(st, "Road", path, "", "", 2, false, false, true, &out, &errOut); code != 0 {
		t.Fatalf("export playlist dry-run code=%d stderr=%q", code, errOut.String())
	}
	want := "Would export 2 tracks to " + path + "\n"
	if out.String() != want {
		t.Fatalf("stdout = %q, want %q", out.String(), want)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("dry-run created %s", path)
	}
	out.Reset()
	errOut.Reset()
	if code := runExportPlaylist(st, "Road", path, "", "", 0, false, false, true, &out, &errOut); code != 0 || out.String() != "Would export 3 tracks to "+path+"\n" {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, out.String(), errOut.String())
	}
	// Missing playlist still fails at runtime even in dry-run.
	out.Reset()
	errOut.Reset()
	if code := runExportPlaylist(st, "Nope", path, "", "", 0, false, false, true, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing playlist code=%d stderr=%q", code, errOut.String())
	}
	// Queue export.
	qPath := filepath.Join(dir, "q.m3u")
	out.Reset()
	errOut.Reset()
	if code := runExportQueue(st, qPath, "", false, false, "", 0, true, &out, &errOut); code != 0 || out.String() != "Would export 2 tracks to "+qPath+"\n" {
		t.Fatalf("queue code=%d stdout=%q stderr=%q", code, out.String(), errOut.String())
	}
	if _, err := os.Stat(qPath); !os.IsNotExist(err) {
		t.Fatalf("dry-run created %s", qPath)
	}
	// Search export.
	sPath := filepath.Join(dir, "s.m3u")
	out.Reset()
	errOut.Reset()
	if code := runSearchExport(st, "a", sPath, false, false, "", 1, true, &out, &errOut); code != 0 || out.String() != "Would export 1 tracks to "+sPath+"\n" {
		t.Fatalf("search code=%d stdout=%q stderr=%q", code, out.String(), errOut.String())
	}
	// Library export.
	lPath := filepath.Join(dir, "l.m3u")
	out.Reset()
	errOut.Reset()
	if code := runListTracks(st, lPath, false, false, "", "", 0, true, &out, &errOut); code != 0 || out.String() != "Would export 3 tracks to "+lPath+"\n" {
		t.Fatalf("library code=%d stdout=%q stderr=%q", code, out.String(), errOut.String())
	}
	// History and top played export.
	hPath := filepath.Join(dir, "h.m3u")
	out.Reset()
	errOut.Reset()
	if code := runHistory(st, hPath, "", "", 0, 0, false, false, true, &out, &errOut); code != 0 || out.String() != "Would export 1 tracks to "+hPath+"\n" {
		t.Fatalf("history code=%d stdout=%q stderr=%q", code, out.String(), errOut.String())
	}
	tPath := filepath.Join(dir, "t.m3u")
	out.Reset()
	errOut.Reset()
	if code := runTopPlayed(st, tPath, "", "", 0, 0, false, false, true, &out, &errOut); code != 0 || out.String() != "Would export 1 tracks to "+tPath+"\n" {
		t.Fatalf("top played code=%d stdout=%q stderr=%q", code, out.String(), errOut.String())
	}
	// Export all playlists into a fresh directory (must not be created).
	allDir := filepath.Join(dir, "out")
	out.Reset()
	errOut.Reset()
	if code := runExportAllPlaylists(st, allDir, "", "", 0, false, false, true, &out, &errOut); code != 0 || out.String() != "Would export 1 playlists to "+allDir+"\n" {
		t.Fatalf("export all code=%d stdout=%q stderr=%q", code, out.String(), errOut.String())
	}
	if _, err := os.Stat(allDir); !os.IsNotExist(err) {
		t.Fatalf("dry-run created %s", allDir)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("dry-run wrote files: %v", entries)
	}
}
