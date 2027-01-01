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

func importCSVStore(t *testing.T) (*store.Store, string) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "imp.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for i, tr := range []library.Track{
		{ID: "a", Path: filepath.Join(dir, "one.mp3"), Title: "Alpha", Artist: "A", Duration: 2 * 60e9, FileFormat: "MP3"},
		{ID: "b", Path: filepath.Join(dir, "two.flac"), Title: "Beta", Artist: "B", Duration: 3 * 60e9, FileFormat: "FLAC"},
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	return st, dir
}

func TestImportPlaylistFromCSV(t *testing.T) {
	st, dir := importCSVStore(t)
	listDir := t.TempDir()
	csvPath := filepath.Join(listDir, "road.csv")
	body := "artist,title,album,path\n" +
		"A,Alpha,,one.mp3\n" +
		"B,Beta,," + filepath.Join(dir, "two.flac") + "\n" +
		"A,Alpha,," + filepath.Join(dir, "one.mp3") + "\n" +
		"A,Alpha,," + filepath.Join(dir, "one.mp3") + "\n"
	if err := os.WriteFile(csvPath, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runImportPlaylist(st, csvPath, "", true, &out, &errOut); code != 0 || out.String() != "Would import 2 tracks into road\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runImportPlaylist(st, csvPath, "", false, &out, &errOut); code != 0 || out.String() != "Imported 2 tracks into road\n" {
		t.Fatalf("import: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	pls, _ := st.GetPlaylists()
	var id string
	for _, p := range pls {
		if p.Name == "road" {
			id = p.ID
		}
	}
	tracks, _ := st.GetPlaylistTracks(id)
	if len(tracks) != 2 || tracks[0].ID != "b" || tracks[1].ID != "a" {
		t.Fatalf("imported tracks = %+v", tracks)
	}
	// Missing file and malformed CSV error.
	out.Reset()
	if code := runImportPlaylist(st, filepath.Join(listDir, "nope.csv"), "", false, &out, &errOut); code == 0 {
		t.Fatal("missing csv should fail")
	}
	bad := filepath.Join(listDir, "bad.csv")
	if err := os.WriteFile(bad, []byte("artist,title,path\nA,\"oops\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runImportPlaylist(st, bad, "", false, &out, &errOut); code == 0 || errOut.Len() == 0 {
		t.Fatalf("bad csv code=%d err=%q", code, errOut.String())
	}
}

func TestImportAllPlaylistsMixedFormatsAndQueueCSV(t *testing.T) {
	st, dir := importCSVStore(t)
	importDir := filepath.Join(t.TempDir(), "lists")
	if err := os.MkdirAll(importDir, 0o755); err != nil {
		t.Fatal(err)
	}
	m3u := "#EXTM3U\n" + filepath.Join(dir, "one.mp3") + "\n"
	if err := os.WriteFile(filepath.Join(importDir, "a.m3u"), []byte(m3u), 0o644); err != nil {
		t.Fatal(err)
	}
	csvBody := "artist,title,path\nB,Beta," + filepath.Join(dir, "two.flac") + "\n"
	if err := os.WriteFile(filepath.Join(importDir, "b.csv"), []byte(csvBody), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(importDir, "note.txt"), []byte("ignore"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runImportAllPlaylists(st, importDir, "", true, &out, &errOut); code != 0 || out.String() != "Would import 2 playlists (2 tracks)\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runImportAllPlaylists(st, importDir, "List - {name}", false, &out, &errOut); code != 0 || out.String() != "Imported 2 playlists (2 tracks)\n" {
		t.Fatalf("import: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	pls, _ := st.GetPlaylists()
	names := []string{}
	for _, p := range pls {
		if p.ID != store.FavoritesPlaylistID {
			names = append(names, p.Name)
		}
	}
	if strings.Join(names, ",") != "List - a,List - b" {
		t.Fatalf("names = %v", names)
	}
	csvPath := filepath.Join(dir, "queue.csv")
	if err := os.WriteFile(csvPath, []byte("artist,title,path\nA,Alpha,"+filepath.Join(dir, "one.mp3")+"\nB,Beta,"+filepath.Join(dir, "two.flac")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runImportQueue(st, csvPath, false, &out, &errOut); code != 0 || out.String() != "Queued 2 tracks\n" {
		t.Fatalf("queue: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	csv2 := filepath.Join(dir, "next.csv")
	if err := os.WriteFile(csv2, []byte("path\n"+filepath.Join(dir, "two.flac")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runImportQueueNext(st, csv2, false, &out, &errOut); code != 0 {
		t.Fatalf("queue next: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	raw, _ := st.GetSetting(store.KeyQueueIDs)
	if raw != `["a","b"]` {
		t.Fatalf("queue = %q", raw)
	}
}
