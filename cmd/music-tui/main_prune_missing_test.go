package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func TestParseArgsPruneMissing(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--prune-missing"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.pruneMissing || cli.dryRun {
		t.Fatalf("cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--prune-missing", "--dry-run"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.pruneMissing || !cli.dryRun {
		t.Fatalf("dry-run cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !bytes.Contains(out.Bytes(), []byte("--prune-missing")) {
		t.Fatalf("help missing --prune-missing")
	}
	for _, args := range [][]string{
		{"--prune-missing", "--stats"},
		{"--prune-missing", "--missing-files"},
		{"--prune-missing", "--prune-missing", "--list-playlists"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunPruneMissingRemovesTracksAndReferences(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "prune.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	dir := t.TempDir()
	present := filepath.Join(dir, "present.mp3")
	if err := os.WriteFile(present, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	gone := filepath.Join(dir, "gone.mp3")
	for i, tr := range []library.Track{
		{ID: "p1", Path: present, Title: "Present"},
		{ID: "g1", Path: gone, Title: "Gone"},
		{ID: "e1", Path: "", Title: "Empty"},
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(pl.ID, "p1", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(pl.ID, "g1", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlay("g1"); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlay("p1"); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(store.KeyLyricsOffsetPrefix+"g1", "100"); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(store.KeyLyricsOffsetPrefix+"p1", "200"); err != nil {
		t.Fatal(err)
	}

	// Dry-run reports without changing anything.
	var out, errOut bytes.Buffer
	if code := runPruneMissing(st, true, &out, &errOut); code != 0 {
		t.Fatalf("dry-run code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Would remove 2 missing tracks\n" {
		t.Fatalf("dry-run out = %q", out.String())
	}
	tracks, err := st.AllTracks()
	if err != nil || len(tracks) != 3 {
		t.Fatalf("dry-run modified library: %d tracks err=%v", len(tracks), err)
	}

	out.Reset()
	if code := runPruneMissing(st, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Removed 2 missing tracks\n" {
		t.Fatalf("out = %q", out.String())
	}
	tracks, err = st.AllTracks()
	if err != nil || len(tracks) != 1 || tracks[0].ID != "p1" {
		t.Fatalf("remaining tracks = %+v err=%v", tracks, err)
	}
	plTracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil || len(plTracks) != 1 || plTracks[0].ID != "p1" {
		t.Fatalf("playlist tracks = %+v err=%v", plTracks, err)
	}
	hist, err := st.RecentTrackEntries(0)
	if err != nil || len(hist) != 1 || hist[0].Track.ID != "p1" {
		t.Fatalf("history = %+v err=%v", hist, err)
	}
	settings, err := st.AllSettings()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := settings[store.KeyLyricsOffsetPrefix+"g1"]; ok {
		t.Fatalf("orphan lyrics offset kept: %v", settings)
	}
	if v, ok := settings[store.KeyLyricsOffsetPrefix+"p1"]; !ok || v != "200" {
		t.Fatalf("kept track lyrics offset = %q ok=%v", v, ok)
	}

	// Second run: nothing left to prune.
	out.Reset()
	if code := runPruneMissing(st, false, &out, &errOut); code != 0 || out.String() != "Removed 0 missing tracks\n" {
		t.Fatalf("second run code=%d out=%q", code, out.String())
	}
}

func TestRunPruneMissingEmptyLibrary(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "empty-prune.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	var out, errOut bytes.Buffer
	if code := runPruneMissing(st, false, &out, &errOut); code != 0 || out.String() != "Removed 0 missing tracks\n" {
		t.Fatalf("code=%d out=%q", code, out.String())
	}
}
