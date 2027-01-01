package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func removePlaylistStore(t *testing.T) (*store.Store, store.Playlist) {
	t.Helper()
	st := openTestStore(t)
	for i, spec := range []struct{ id, title, genre string }{
		{"a", "Alpha", "Jazz"},
		{"b", "Bravo", "Jazz"},
		{"c", "Charlie", "Rock"},
	} {
		if err := st.UpsertTrack(library.Track{ID: spec.id, Path: "/m/" + spec.id + ".mp3", Title: spec.title, Genre: spec.genre}, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	road, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "b"} {
		if err := st.AddTrackToPlaylist(road.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	at := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	for _, id := range []string{"a", "b", "c"} {
		if err := st.RecordPlayAt(id, at); err != nil {
			t.Fatal(err)
		}
	}
	return st, road
}

func TestParseArgsRemoveHistoryPlaylist(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--remove-history-playlist", "Road"},
		{"--remove-stats-playlist", "Road", "--dry-run"},
		{"--remove-play-log-playlist", "Road", "--remove-play-log-playlist", "Other"},
		{"--remove-history-playlist", "Road", "--remove-history-search", "g:Jazz"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 {
			t.Fatalf("%v: cli=%+v stderr=%q", args, cli, errOut.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--remove-history-playlist", "--remove-stats-playlist", "--remove-play-log-playlist"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %s", want)
		}
	}
	for _, args := range [][]string{
		{"--remove-history-playlist"},
		{"--remove-history-playlist", "  "},
		{"--remove-stats-playlist", ""},
		{"--remove-play-log-playlist", " "},
		{"--remove-history-playlist", "Road", "--stats"},
		{"--remove-stats-playlist", "Road", "--clear-stats"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunRemoveHistoryByPlaylist(t *testing.T) {
	st, _ := removePlaylistStore(t)
	var out, errOut bytes.Buffer
	if code := runRemoveHistory(st, nil, nil, []string{"Road"}, true, &out, &errOut); code != 0 || out.String() != "Would remove 2 history entries\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runRemoveHistory(st, nil, nil, []string{"Road"}, false, &out, &errOut); code != 0 || out.String() != "Removed 2 history entries\n" {
		t.Fatalf("remove: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	entries, err := st.RecentTrackEntries(0)
	if err != nil || len(entries) != 1 || entries[0].Track.ID != "c" {
		t.Fatalf("remaining history = %+v err=%v, want only c", entries, err)
	}
	// Union with search dedupes: Road already cleared, query t:Charlie removes c.
	out.Reset()
	if code := runRemoveHistory(st, nil, []string{"t:Charlie"}, []string{"Road"}, false, &out, &errOut); code != 0 || out.String() != "Removed 1 history entries\n" {
		t.Fatalf("union: code=%d out=%q", code, out.String())
	}
	// Unknown playlist exits 1.
	out.Reset()
	errOut.Reset()
	if code := runRemoveHistory(st, nil, nil, []string{"Missing"}, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("unknown: code=%d err=%q", code, errOut.String())
	}
}

func TestRunRemoveStatsByPlaylist(t *testing.T) {
	st, _ := removePlaylistStore(t)
	var out, errOut bytes.Buffer
	if code := runRemoveStats(st, nil, nil, []string{"Road"}, true, &out, &errOut); code != 0 || out.String() != "Would remove 2 play stats\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runRemoveStats(st, nil, nil, []string{"Road"}, false, &out, &errOut); code != 0 || out.String() != "Removed 2 play stats\n" {
		t.Fatalf("remove: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	for _, id := range []string{"a", "b"} {
		stat, err := st.TrackPlayStats(id)
		if err != nil || stat.PlayCount != 0 {
			t.Fatalf("%s stats = %+v err=%v, want 0", id, stat, err)
		}
	}
	stat, err := st.TrackPlayStats("c")
	if err != nil || stat.PlayCount != 1 {
		t.Fatalf("c stats = %+v err=%v, want 1", stat, err)
	}
}

func TestRunRemovePlayLogByPlaylist(t *testing.T) {
	st, _ := removePlaylistStore(t)
	var out, errOut bytes.Buffer
	if code := runRemovePlayLog(st, nil, nil, []string{"Road"}, true, &out, &errOut); code != 0 || out.String() != "Would remove 2 play-log entries\n" {
		t.Fatalf("dry: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runRemovePlayLog(st, nil, nil, []string{"Road"}, false, &out, &errOut); code != 0 || out.String() != "Removed 2 play-log entries\n" {
		t.Fatalf("remove: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	rows, err := st.PlayLogRows()
	if err != nil || len(rows) != 1 || rows[0].TrackID != "c" {
		t.Fatalf("remaining play log = %+v err=%v", rows, err)
	}
	out.Reset()
	errOut.Reset()
	if code := runRemovePlayLog(st, nil, nil, []string{"Missing"}, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("unknown: code=%d err=%q", code, errOut.String())
	}
}
