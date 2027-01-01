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

func favoritesExportStore(t *testing.T) (*store.Store, string, string) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "fav.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	one := filepath.Join(dir, "one.mp3")
	two := filepath.Join(dir, "two.flac")
	for i, tr := range []library.Track{
		{ID: "a", Path: one, Title: "Alpha", Artist: "Y", Album: "One", Duration: 2 * 60e9, FileFormat: "MP3"},
		{ID: "b", Path: two, Title: "Beta", Artist: "X", Album: "Two", Duration: 3 * 60e9, FileFormat: "FLAC"},
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "a", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "b", 1); err != nil {
		t.Fatal(err)
	}
	return st, one, two
}

func TestParseArgsFavoritesExport(t *testing.T) {
	var out, errOut bytes.Buffer
	accept := [][]string{
		{"--list-favorites", "--export-out", "/tmp/fav.m3u"},
		{"--list-favorites-json", "--export-out", "/tmp/fav.m3u"},
		{"--list-favorites", "--export-out", "/tmp/fav.m3u", "--dry-run"},
		{"--list-favorites", "--export-out", "/tmp/fav.m3u", "--absolute"},
		{"--list-favorites", "--export-out", "/tmp/fav.csv", "--csv"},
		{"--list-favorites", "--query", "alpha", "--sort-by", "title", "--limit", "1", "--export-out", "/tmp/fav.m3u"},
	}
	for _, args := range accept {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || cli.exportOut == "" {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	reject := [][]string{
		{"--export-out", "/tmp/x.m3u"},
		{"--list-favorites", "--export-out", "  "},
		{"--list-favorites", "--export-out", "/tmp/x.csv", "--csv", "--absolute"},
		{"--list-favorites", "--export-out", "/tmp/x.m3u", "--stats"},
		{"--list-favorites", "--csv"},
		{"--list-favorites", "--absolute"},
	}
	for _, args := range reject {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunListFavoritesExport(t *testing.T) {
	st, one, two := favoritesExportStore(t)
	var out, errOut bytes.Buffer
	dir := t.TempDir()
	m3u := filepath.Join(dir, "fav.m3u")
	if code := runListFavorites(st, m3u, "", "title", 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 2 tracks to "+m3u+"\n" {
		t.Fatalf("m3u: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	data, err := os.ReadFile(m3u)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.HasPrefix(text, "#EXTM3U\n") || !strings.Contains(text, one) || !strings.Contains(text, two) {
		t.Fatalf("m3u content = %q", text)
	}
	if strings.Index(text, one) > strings.Index(text, two) {
		t.Fatalf("sort title order not applied: %q", text)
	}
	// query + limit restrict the export.
	out.Reset()
	q := filepath.Join(dir, "q.m3u")
	if code := runListFavorites(st, q, "beta", "", 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 1 tracks to "+q+"\n" {
		t.Fatalf("query: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if data, _ := os.ReadFile(q); !strings.Contains(string(data), two) || strings.Contains(string(data), one) {
		t.Fatalf("query content = %q", data)
	}
	// csv.
	out.Reset()
	csvPath := filepath.Join(dir, "fav.csv")
	if code := runListFavorites(st, csvPath, "", "", 0, false, true, false, &out, &errOut); code != 0 || out.String() != "Exported 2 tracks to "+csvPath+"\n" {
		t.Fatalf("csv: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if data, _ := os.ReadFile(csvPath); !strings.Contains(string(data), "Alpha") || !strings.Contains(string(data), "Beta") {
		t.Fatalf("csv content = %q", data)
	}
	// absolute M3U contains an absolute path.
	out.Reset()
	abs := filepath.Join(dir, "abs.m3u")
	if code := runListFavorites(st, abs, "", "", 0, true, false, false, &out, &errOut); code != 0 {
		t.Fatalf("absolute: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if data, _ := os.ReadFile(abs); !strings.Contains(string(data), one) {
		t.Fatalf("absolute content = %q", data)
	}
	// dry-run writes nothing.
	out.Reset()
	dry := filepath.Join(dir, "dry.m3u")
	if code := runListFavorites(st, dry, "", "", 0, false, false, true, &out, &errOut); code != 0 || out.String() != "Would export 2 tracks to "+dry+"\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if _, err := os.Stat(dry); !os.IsNotExist(err) {
		t.Fatalf("dry-run created file: %v", err)
	}
	// empty favorites writes a header-only M3U.
	if _, err := st.ClearPlaylistTracks(store.FavoritesPlaylistID); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	empty := filepath.Join(dir, "empty.m3u")
	if code := runListFavorites(st, empty, "", "", 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 0 tracks to "+empty+"\n" {
		t.Fatalf("empty: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if data, _ := os.ReadFile(empty); string(data) != "#EXTM3U\n" {
		t.Fatalf("empty m3u = %q", data)
	}
}
