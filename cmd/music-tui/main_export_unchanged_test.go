package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func exportUnchangedStore(t *testing.T) (*store.Store, []library.Track) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "export.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "a", 0); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	tracks := []library.Track{
		{ID: "a", Path: filepath.Join(dir, "one.mp3"), Title: "Alpha", Artist: "Y", Album: "One", Duration: 2 * 60e9, FileFormat: "MP3"},
		{ID: "b", Path: filepath.Join(dir, "two.flac"), Title: "Beta", Artist: "X", Album: "Two", Duration: 3 * 60e9, FileFormat: "FLAC"},
	}
	for i, tr := range tracks {
		if err := os.WriteFile(tr.Path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	road, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"a", "b"} {
		if err := st.AddTrackToPlaylist(road.ID, id, 0); err != nil {
			t.Fatal(err)
		}
	}
	return st, tracks
}

func TestExportUnchangedSkipsWrite(t *testing.T) {
	st, _ := exportUnchangedStore(t)
	dir := t.TempDir()
	out := filepath.Join(dir, "list.m3u")
	var o, e bytes.Buffer
	if code := runListTracks(st, out, false, false, "", "title", 0, false, &o, &e); code != 0 {
		t.Fatalf("first export: code=%d stderr=%q", code, e.String())
	}
	if !strings.Contains(o.String(), "Exported 2 tracks to "+out) {
		t.Fatalf("first output = %q", o.String())
	}
	old := time.Now().Add(-2 * time.Hour).Truncate(time.Second)
	if err := os.Chtimes(out, old, old); err != nil {
		t.Fatal(err)
	}
	o.Reset()
	if code := runListTracks(st, out, false, false, "", "title", 0, false, &o, &e); code != 0 {
		t.Fatalf("second export: code=%d stderr=%q", code, e.String())
	}
	if !strings.Contains(o.String(), "Unchanged "+out+" (2 tracks)") {
		t.Fatalf("second output = %q", o.String())
	}
	fi, err := os.Stat(out)
	if err != nil {
		t.Fatal(err)
	}
	if !fi.ModTime().Equal(old) {
		t.Fatalf("unchanged export rewrote file: mtime=%v want %v", fi.ModTime(), old)
	}
	// Different content rewrites the file.
	o.Reset()
	if code := runListTracks(st, out, false, false, "", "title", 1, false, &o, &e); code != 0 {
		t.Fatalf("limited export: code=%d stderr=%q", code, e.String())
	}
	if !strings.Contains(o.String(), "Exported 1 tracks to "+out) {
		t.Fatalf("limited output = %q", o.String())
	}
	if fi2, _ := os.Stat(out); fi2.ModTime().Equal(old) {
		t.Fatalf("changed content did not rewrite file")
	}
}

func TestExportUnchangedCSVAndDryRun(t *testing.T) {
	st, _ := exportUnchangedStore(t)
	dir := t.TempDir()
	out := filepath.Join(dir, "list.csv")
	var o, e bytes.Buffer
	if code := runListTracks(st, out, false, true, "", "title", 0, true, &o, &e); code != 0 {
		t.Fatalf("dry-run: code=%d", code)
	}
	if !strings.Contains(o.String(), "Would export 2 tracks to "+out) {
		t.Fatalf("dry-run output = %q", o.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatalf("dry-run wrote %s", out)
	}
	o.Reset()
	if code := runListTracks(st, out, false, true, "", "title", 0, false, &o, &e); code != 0 {
		t.Fatalf("csv export: code=%d stderr=%q", code, e.String())
	}
	if !strings.Contains(o.String(), "Exported 2 tracks to "+out) {
		t.Fatalf("csv output = %q", o.String())
	}
	o.Reset()
	if code := runListTracks(st, out, false, true, "", "title", 0, false, &o, &e); code != 0 {
		t.Fatalf("csv export again: code=%d stderr=%q", code, e.String())
	}
	if !strings.Contains(o.String(), "Unchanged "+out+" (2 tracks)") {
		t.Fatalf("csv second output = %q", o.String())
	}
	if strings.Contains(o.String(), "Exported") {
		t.Fatalf("csv second output mentions Exported: %q", o.String())
	}
}

func TestExportUnchangedDomains(t *testing.T) {
	st, _ := exportUnchangedStore(t)
	dir := t.TempDir()
	check := func(name string, n int, run func(out string, o, e *bytes.Buffer) int, ext string) {
		t.Helper()
		out := filepath.Join(dir, name+ext)
		var o, e bytes.Buffer
		if code := run(out, &o, &e); code != 0 {
			t.Fatalf("%s first: code=%d stderr=%q", name, code, e.String())
		}
		if !strings.Contains(o.String(), "Exported "+itoa(n)+" tracks to "+out) {
			t.Fatalf("%s first output = %q", name, o.String())
		}
		o.Reset()
		if code := run(out, &o, &e); code != 0 {
			t.Fatalf("%s second: code=%d stderr=%q", name, code, e.String())
		}
		if !strings.Contains(o.String(), "Unchanged "+out+" ("+itoa(n)+" tracks)") {
			t.Fatalf("%s second output = %q", name, o.String())
		}
	}
	check("playlist-tracks", 2, func(out string, o, e *bytes.Buffer) int {
		return runPlaylistTracks(st, "Road", out, "", "title", 0, false, false, false, o, e)
	}, ".m3u")
	check("export-playlist", 2, func(out string, o, e *bytes.Buffer) int {
		return runExportPlaylist(st, "Road", out, "", "title", 0, false, true, false, o, e)
	}, ".csv")
	check("favorites", 1, func(out string, o, e *bytes.Buffer) int {
		return runListFavorites(st, out, "", "title", 0, false, false, false, o, e)
	}, ".m3u")
	check("search", 1, func(out string, o, e *bytes.Buffer) int {
		return runSearchExport(st, "alpha", out, false, false, "title", 0, false, o, e)
	}, ".m3u")
}

func TestExportUnchangedMissingFiles(t *testing.T) {
	st, tracks := exportUnchangedStore(t)
	if err := os.Remove(tracks[0].Path); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertTrack(library.Track{ID: "c", Path: filepath.Join(t.TempDir(), "gone.mp3"), Title: "Gone", Artist: "Z"}, 3); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "missing.m3u")
	var o, e bytes.Buffer
	if code := runMissingFilesExport(st, out, "", "title", 0, false, false, false, &o, &e); code != 0 {
		t.Fatalf("first: code=%d stderr=%q", code, e.String())
	}
	if !strings.Contains(o.String(), "Exported 2 tracks to "+out) {
		t.Fatalf("first output = %q", o.String())
	}
	o.Reset()
	if code := runMissingFilesExport(st, out, "", "title", 0, false, false, false, &o, &e); code != 0 {
		t.Fatalf("second: code=%d stderr=%q", code, e.String())
	}
	if !strings.Contains(o.String(), "Unchanged "+out+" (2 tracks)") {
		t.Fatalf("second output = %q", o.String())
	}
}

func itoa(n int) string {
	return strconv.Itoa(n)
}
