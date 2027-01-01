package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func sortDescStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(t.TempDir() + "/sortdesc.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	for i, tr := range []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "Alpha", Artist: "Zed", Album: "One", Year: "2001", FileFormat: "MP3", Duration: 3 * 60e9},
		{ID: "b", Path: "/m/b.flac", Title: "Bravo", Artist: "Amy", Album: "Two", Year: "2005", FileFormat: "FLAC", Duration: 1 * 60e9},
		{ID: "c", Path: "/m/c.flac", Title: "Charlie", Artist: "Mike", Album: "One", Year: "2010", FileFormat: "FLAC", Duration: 2 * 60e9},
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	return st
}

func TestParseArgsSortDesc(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--list-tracks", "--sort-by", "title", "--sort-desc"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.sortDesc || cli.sortBy != "title" {
		t.Fatalf("cli=%+v stderr=%q", cli, errOut.String())
	}
	cli = parseArgsFull([]string{"--history", "--sort-by-field", "title", "--sort-desc"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.sortDesc {
		t.Fatalf("sort-by-field cli=%+v stderr=%q", cli, errOut.String())
	}
	for _, args := range [][]string{
		{"--list-tracks", "--sort-desc"},
		{"--sort-desc"},
		{"--stats", "--sort-desc"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--sort-desc") {
		t.Fatal("help missing --sort-desc")
	}
}

func TestSortDescReversesLists(t *testing.T) {
	prev := sortDesc
	t.Cleanup(func() { sortDesc = prev })
	st := sortDescStore(t)

	var out, errOut bytes.Buffer
	if code := runListTracksJSON(st, "", "title", 0, &out, &errOut); code != 0 {
		t.Fatalf("asc json code=%d err=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), `"Alpha"`) || strings.Index(out.String(), `"Alpha"`) > strings.Index(out.String(), `"Charlie"`) {
		t.Fatalf("asc order unexpected: %s", out.String())
	}
	out.Reset()
	sortDesc = true
	if code := runListTracksJSON(st, "", "title", 0, &out, &errOut); code != 0 {
		t.Fatalf("desc json code=%d err=%q", code, errOut.String())
	}
	if strings.Index(out.String(), `"Charlie"`) > strings.Index(out.String(), `"Alpha"`) {
		t.Fatalf("desc order unexpected: %s", out.String())
	}
	// Text list tracks reversed.
	out.Reset()
	sortDesc = false
	if code := runListTracks(st, "", false, false, "", "title", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("asc list code=%d", code)
	}
	if strings.Index(out.String(), "Alpha") > strings.Index(out.String(), "Charlie") {
		t.Fatalf("asc text unexpected: %s", out.String())
	}
	out.Reset()
	sortDesc = true
	if code := runListTracks(st, "", false, false, "", "title", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("desc list code=%d", code)
	}
	if strings.Index(out.String(), "Charlie") > strings.Index(out.String(), "Alpha") {
		t.Fatalf("desc text unexpected: %s", out.String())
	}
	// Limit applies after reversal: first track is Charlie.
	out.Reset()
	if code := runListTracks(st, "", false, false, "", "title", 1, false, &out, &errOut); code != 0 || !strings.HasPrefix(out.String(), "Mike\tCharlie\t") {
		t.Fatalf("desc limit out=%q", out.String())
	}
	// Album groups reversed.
	out.Reset()
	if code := runListAlbumsJSON(st, "", "name", 0, &out, &errOut); code != 0 {
		t.Fatalf("albums code=%d", code)
	}
	if strings.Index(out.String(), `"One"`) > strings.Index(out.String(), `"Two"`) {
		t.Fatalf("desc albums unexpected: %s", out.String())
	}
	// Missing files: none, but reversed output still works.
	out.Reset()
	if code := runMissingFilesJSON(st, "", "title", 0, &out, &errOut); code != 0 || strings.Index(out.String(), `"Charlie"`) > strings.Index(out.String(), `"Alpha"`) {
		t.Fatalf("missing out=%q", out.String())
	}
	// Search history reversed.
	sortDesc = false
	if err := st.SetSetting(store.KeySearchHistory, `["a","b","c"]`); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runListSearchHistory(st, "", "text", 0, &out, &errOut); code != 0 || out.String() != "a\nb\nc\n3 search history entries\n" {
		t.Fatalf("hist asc=%q", out.String())
	}
	out.Reset()
	sortDesc = true
	if code := runListSearchHistory(st, "", "text", 0, &out, &errOut); code != 0 || out.String() != "c\nb\na\n3 search history entries\n" {
		t.Fatalf("hist desc=%q", out.String())
	}
	// Settings list reversed by key.
	out.Reset()
	if code := runListSettings(st, "", "key", 0, &out, &errOut); code != 0 {
		t.Fatalf("settings code=%d", code)
	}
	// Sort playlist and sort queue with desc.
	sortDesc = false
	pl, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "b", "c"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	sortDesc = true
	out.Reset()
	if code := runSortPlaylist(st, "Road", "title", false, &out, &errOut); code != 0 {
		t.Fatalf("sort playlist code=%d err=%q", code, errOut.String())
	}
	tracks, _ := st.GetPlaylistTracks(pl.ID)
	if len(tracks) != 3 || tracks[0].Title != "Charlie" || tracks[2].Title != "Alpha" {
		t.Fatalf("sorted playlist = %+v", tracks)
	}
	if err := st.SetSetting(store.KeyLanguage, "zh"); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runListSettings(st, "", "key", 0, &out, &errOut); code != 0 {
		t.Fatalf("settings2 code=%d", code)
	}
	lines2 := strings.Split(strings.TrimSpace(out.String()), "\n")
	if lines2[0] != "search_history\t[\"a\",\"b\",\"c\"]" || lines2[len(lines2)-1] != "language\tzh" {
		t.Fatalf("settings2 not descending: %v", lines2)
	}
	if err := saveQueueIDs(st, []string{"a", "b", "c"}); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runSortQueue(st, "title", false, &out, &errOut); code != 0 {
		t.Fatalf("sort queue code=%d err=%q", code, errOut.String())
	}
	raw, _ := st.GetSetting(store.KeyQueueIDs)
	if raw != `["c","b","a"]` {
		t.Fatalf("sorted queue = %q", raw)
	}
}
