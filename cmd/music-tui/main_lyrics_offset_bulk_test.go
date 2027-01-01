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

func lyricsOffsetBulkStore(t *testing.T) (*store.Store, string) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "lob.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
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
	pl, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "c"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "b", 0); err != nil {
		t.Fatal(err)
	}
	return st, pl.ID
}

func TestParseArgsLyricsOffsetBulk(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--lyrics-offset-playlist", "Road", "--offset-ms", "500"},
		{"--lyrics-offset-playlist", "Road", "--offset-ms", "-500", "--dry-run"},
		{"--remove-lyrics-offset-search", "g:Jazz"},
		{"--remove-lyrics-offset-playlist", "Road", "--remove-lyrics-offset-search", "t:Alpha"},
		{"--remove-lyrics-offset-playlist", "Road", "--dry-run"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 {
			t.Fatalf("%v: cli=%+v stderr=%q", args, cli, errOut.String())
		}
	}
	cli := parseArgsFull([]string{"--remove-lyrics-offset-search", "g:Jazz", "--remove-lyrics-offset-playlist", "Road"}, &out, &errOut)
	if len(cli.lyricsOffsetsRemoveSearch) != 1 || len(cli.lyricsOffsetsRemovePlaylist) != 1 {
		t.Fatalf("list flags not collected: %+v", cli)
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--lyrics-offset-playlist", "--remove-lyrics-offset-search", "--remove-lyrics-offset-playlist"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %s", want)
		}
	}
	for _, args := range [][]string{
		{"--lyrics-offset-playlist"},
		{"--lyrics-offset-playlist", "  ", "--offset-ms", "5"},
		{"--lyrics-offset-playlist", "Road"},
		{"--lyrics-offset-playlist", "Road", "--offset-ms", "5", "--lyrics-offset", "/m/a.mp3"},
		{"--lyrics-offset-playlist", "Road", "--offset-ms", "5", "--lyrics-offset-search", "g:Jazz"},
		{"--lyrics-offset-playlist", "Road", "--offset-ms", "5", "--stats"},
		{"--lyrics-offset-playlist", "Road", "--offset-ms", "5", "--clear-lyrics-offsets"},
		{"--offset-ms", "10"},
		{"--remove-lyrics-offset-search"},
		{"--remove-lyrics-offset-search", "  "},
		{"--remove-lyrics-offset-playlist"},
		{"--remove-lyrics-offset-playlist", "  "},
		{"--remove-lyrics-offset-search", "g:Jazz", "--stats"},
		{"--remove-lyrics-offset-playlist", "Road", "--clear-lyrics-offsets"},
		{"--remove-lyrics-offset-search", "g:Jazz", "--lyrics-offset-search", "g:Jazz", "--offset-ms", "5"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunLyricsOffsetPlaylist(t *testing.T) {
	st, _ := lyricsOffsetBulkStore(t)
	var out, errOut bytes.Buffer
	if code := runLyricsOffsetPlaylist(st, "Road", 500, true, &out, &errOut); code != 0 || out.String() != "Would set lyrics offset for 2 tracks to +0.5s\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if got := savedLyricsOffsetMs(st, "a"); got != 0 {
		t.Fatalf("dry wrote offset %d", got)
	}
	out.Reset()
	if code := runLyricsOffsetPlaylist(st, "Road", -99999, false, &out, &errOut); code != 0 || out.String() != "Set lyrics offset for 2 tracks to -30.0s\n" {
		t.Fatalf("set: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	for _, id := range []string{"a", "c"} {
		if got := savedLyricsOffsetMs(st, id); got != -30000 {
			t.Fatalf("%s offset = %d, want -30000", id, got)
		}
	}
	if got := savedLyricsOffsetMs(st, "b"); got != 0 {
		t.Fatalf("b offset = %d, want 0", got)
	}
	// Favorites is accepted case-insensitively and lists its own tracks.
	out.Reset()
	if code := runLyricsOffsetPlaylist(st, "FAVORITES", 250, false, &out, &errOut); code != 0 || out.String() != "Set lyrics offset for 1 tracks to +0.2s\n" {
		t.Fatalf("favorites: code=%d out=%q", code, out.String())
	}
	if got := savedLyricsOffsetMs(st, "b"); got != 250 {
		t.Fatalf("b offset = %d, want 250", got)
	}
	out.Reset()
	if code := runLyricsOffsetPlaylist(st, "nope", 250, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("unknown: code=%d err=%q", code, errOut.String())
	}
}

func TestRunRemoveLyricsOffsets(t *testing.T) {
	st, _ := lyricsOffsetBulkStore(t)
	set := func(id string, ms int64) {
		t.Helper()
		if err := st.SetSetting(store.KeyLyricsOffsetPrefix+id, itoa64(ms)); err != nil {
			t.Fatal(err)
		}
	}
	set("a", 500)
	set("b", -200)
	set("c", 100)
	// Orphan key for a track no longer in the library stays untouched.
	set("gone", 900)

	var out, errOut bytes.Buffer
	// Search selector removes only matching tracks.
	if code := runRemoveLyricsOffsets(st, nil, []string{"g:Jazz"}, true, &out, &errOut); code != 0 || out.String() != "Would remove 2 lyrics offsets\n" {
		t.Fatalf("dry search: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if got := savedLyricsOffsetMs(st, "a"); got != 500 {
		t.Fatalf("dry removed a offset: %d", got)
	}
	out.Reset()
	if code := runRemoveLyricsOffsets(st, nil, []string{"g:Jazz"}, false, &out, &errOut); code != 0 || out.String() != "Removed 2 lyrics offsets\n" {
		t.Fatalf("search: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if got := savedLyricsOffsetMs(st, "a"); got != 0 {
		t.Fatalf("a offset = %d, want 0", got)
	}
	if got := savedLyricsOffsetMs(st, "b"); got != 0 {
		t.Fatalf("b offset = %d, want 0", got)
	}
	if got := savedLyricsOffsetMs(st, "c"); got != 100 {
		t.Fatalf("c offset = %d, want 100", got)
	}
	if got := savedLyricsOffsetMs(st, "gone"); got != 900 {
		t.Fatalf("orphan offset = %d, want 900", got)
	}
	// Union of playlist (Road: a, c) and search (t:Alpha: a) with only c and a
	// holding offsets: a was already cleared, so only c is removed.
	set("a", 300)
	out.Reset()
	if code := runRemoveLyricsOffsets(st, []string{"Road"}, []string{"t:Alpha"}, false, &out, &errOut); code != 0 || out.String() != "Removed 2 lyrics offsets\n" {
		t.Fatalf("union: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if got := savedLyricsOffsetMs(st, "a"); got != 0 {
		t.Fatalf("a offset = %d, want 0", got)
	}
	if got := savedLyricsOffsetMs(st, "c"); got != 0 {
		t.Fatalf("c offset = %d, want 0", got)
	}
	if got := savedLyricsOffsetMs(st, "gone"); got != 900 {
		t.Fatalf("orphan offset = %d, want 900", got)
	}
	// Nothing left for these selectors prints 0.
	out.Reset()
	if code := runRemoveLyricsOffsets(st, []string{"Road"}, nil, false, &out, &errOut); code != 0 || out.String() != "Removed 0 lyrics offsets\n" {
		t.Fatalf("none: code=%d out=%q", code, out.String())
	}
	// Unknown playlist fails with exit 1 before touching anything.
	set("a", 400)
	out.Reset()
	errOut.Reset()
	if code := runRemoveLyricsOffsets(st, []string{"nope"}, nil, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("unknown playlist: code=%d err=%q", code, errOut.String())
	}
	if got := savedLyricsOffsetMs(st, "a"); got != 400 {
		t.Fatalf("unknown playlist removed a offset: %d", got)
	}
}

func itoa64(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var b [24]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
