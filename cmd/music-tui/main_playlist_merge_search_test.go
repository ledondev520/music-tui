package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func playlistMergeSearchStore(t *testing.T) (*store.Store, string, string) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "pms.db"))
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
		{"d", "Dune", "Jazz"},
	} {
		p := filepath.Join(dir, spec.id+".mp3")
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := st.UpsertTrack(library.Track{ID: spec.id, Path: p, Title: spec.title, Genre: spec.genre}, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	src, err := st.CreatePlaylist("Source")
	if err != nil {
		t.Fatal(err)
	}
	dst, err := st.CreatePlaylist("Target")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "b", "c", "d"} {
		if err := st.AddTrackToPlaylist(src.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.AddTrackToPlaylist(dst.ID, "b", 0); err != nil {
		t.Fatal(err)
	}
	return st, src.ID, dst.ID
}

func playlistTrackIDs(t *testing.T, st *store.Store, id string) string {
	t.Helper()
	tracks, err := st.GetPlaylistTracks(id)
	if err != nil {
		t.Fatal(err)
	}
	out := ""
	for i := range tracks {
		if i > 0 {
			out += ","
		}
		out += tracks[i].ID
	}
	return out
}

func TestParseArgsPlaylistMergeSearch(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--merge-playlist", "Source", "--into-playlist", "Target", "--query", "g:Jazz"},
		{"--merge-playlist", "Source", "--into-playlist", "Target", "--query", "g:Jazz", "--sort-by", "title", "--limit", "2", "--dry-run"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || cli.mergePlaylist != "Source" || cli.intoPlaylist != "Target" {
			t.Fatalf("%v: cli=%+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--merge-playlist", "Source", "--query", "g:Jazz"},
		{"--merge-playlist", "Source", "--into-playlist", "Target", "--query", "g:Jazz", "--stats"},
		{"--merge-playlist", "Source", "--into-playlist", "Target", "--sort-by", "title", "--stats"},
		{"--merge-playlist", "Source", "--into-playlist", "Target", "--limit", "2", "--stats"},
		{"--merge-playlist", "Source", "--into-playlist", "Target", "--query", " "},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunPlaylistMergeSearch(t *testing.T) {
	st, srcID, dstID := playlistMergeSearchStore(t)
	var out, errOut bytes.Buffer
	// Dry-run previews the filtered count (Jazz: a, b, d; b already in Target
	// -> 2 missing) without writing.
	if code := runMergePlaylist(st, "Source", "Target", "g:Jazz", "", 0, true, &out, &errOut); code != 0 || out.String() != "Would merge 2 tracks into Target\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if got := playlistTrackIDs(t, st, dstID); got != "b" {
		t.Fatalf("dry changed target: %s", got)
	}
	// Merge the Jazz subset: a and d added after b, in source order.
	out.Reset()
	if code := runMergePlaylist(st, "Source", "Target", "g:Jazz", "", 0, false, &out, &errOut); code != 0 || out.String() != "Merged 2 tracks into Target\n" {
		t.Fatalf("merge: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if got := playlistTrackIDs(t, st, dstID); got != "b,a,d" {
		t.Fatalf("target = %s, want b,a,d", got)
	}
	// Sort by title desc? Sort ascending + limit 1 over all source tracks:
	// Alpha is already in Target -> merged 0.
	out.Reset()
	if code := runMergePlaylist(st, "Source", "Target", "", "title", 1, false, &out, &errOut); code != 0 || out.String() != "Merged 0 tracks into Target\n" {
		t.Fatalf("sort limit: code=%d out=%q", code, out.String())
	}
	// Limit 2 sorted by title desc via global sortDesc flag: Dune (already in
	// Target) and Charlie (new) -> only Charlie is merged.
	oldDesc := sortDesc
	sortDesc = true
	defer func() { sortDesc = oldDesc }()
	out.Reset()
	if code := runMergePlaylist(st, "Source", "Target", "", "title", 2, false, &out, &errOut); code != 0 || out.String() != "Merged 1 tracks into Target\n" {
		t.Fatalf("desc: code=%d out=%q", code, out.String())
	}
	if got := playlistTrackIDs(t, st, dstID); got != "b,a,d,c" {
		t.Fatalf("target after desc = %s, want b,a,d,c", got)
	}
	// Query-filtered merge into a missing destination creates it with only
	// the matching subset.
	out.Reset()
	if code := runMergePlaylist(st, "Source", "Fresh", "g:Rock", "", 0, false, &out, &errOut); code != 0 || out.String() != "Merged 1 tracks into Fresh\n" {
		t.Fatalf("fresh: code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	fresh, err := st.GetPlaylistByName("Fresh")
	if err != nil {
		t.Fatal(err)
	}
	if got := playlistTrackIDs(t, st, fresh.ID); got != "c" {
		t.Fatalf("fresh tracks = %s, want c", got)
	}
	// Source playlist untouched.
	if got := playlistTrackIDs(t, st, srcID); got != "a,b,c,d" {
		t.Fatalf("source changed: %s", got)
	}
	// Unknown source exits 1.
	out.Reset()
	errOut.Reset()
	if code := runMergePlaylist(st, "Missing", "Target", "", "", 0, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing source: code=%d err=%q", code, errOut.String())
	}
}
