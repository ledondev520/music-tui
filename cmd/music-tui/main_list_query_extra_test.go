package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func TestParseArgsListQueryExtra(t *testing.T) {
	var out, errOut bytes.Buffer
	accept := [][]string{
		{"--list-playlists", "--query", "night", "--sort-by", "name", "--limit", "1"},
		{"--list-playlists-json", "--query", "road"},
		{"--list-lyrics-offsets", "--query", "a.mp3", "--sort-by", "offset", "--limit", "2"},
		{"--list-lyrics-offsets-json", "--query", "a"},
		{"--duplicate-report", "--query", "s:X", "--limit", "1"},
		{"--duplicate-report-json", "--query", "s:X", "--limit", "2"},
		{"--scrobble-export", "--limit", "2"},
		{"--scrobble-export-json", "--limit", "1"},
		{"--scrobble-export", "--query", "s:X", "--limit", "1"},
	}
	for _, args := range accept {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	reject := [][]string{
		{"--list-playlists", "--query", " "},
		{"--list-playlists-json", "--query", ""},
		{"--list-lyrics-offsets", "--query", " "},
		{"--list-lyrics-offsets-json", "--query", " "},
		{"--duplicate-report", "--query", " "},
		{"--duplicate-report", "--limit", "0"},
		{"--duplicate-report-json", "--limit", "-1"},
		{"--duplicate-report", "--sort-by", "title"},
		{"--scrobble-export", "--limit", "0"},
		{"--scrobble-export-json", "--limit", "-2"},
		{"--scrobble-export", "--sort-by", "title"},
	}
	for _, args := range reject {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunListQueryExtra(t *testing.T) {
	st, road := seedPlaylistCLIStore(t)
	if err := st.AddTrackToPlaylist(road.ID, "a", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreatePlaylist("Late Night"); err != nil {
		t.Fatal(err)
	}
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	// Playlist query: filter then sort/limit.
	if code := runListPlaylists(st, "night", "", 0, &out, &errOut); code != 0 || out.String() != "Late Night\t0\n" {
		t.Fatalf("list playlists query code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runListPlaylistsJSON(st, "a", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("json query code=%d", code)
	}
	var pls []playlistJSON
	if err := json.Unmarshal(out.Bytes(), &pls); err != nil || len(pls) != 3 {
		t.Fatalf("playlists query all match 'a'? got %+v err=%v", pls, err)
	}
	out.Reset()
	if code := runListPlaylists(st, "fav", "name", 1, &out, &errOut); code != 0 || out.String() != "Favorites\t0\n" {
		t.Fatalf("favorites query out=%q", out.String())
	}
	out.Reset()
	if code := runListPlaylists(st, "zzz", "", 0, &out, &errOut); code != 0 || out.String() != "" {
		t.Fatalf("no match out=%q", out.String())
	}

	// Lyrics offsets query + orphan handling.
	if err := st.SetSetting(store.KeyLyricsOffsetPrefix+"a", "1500"); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(store.KeyLyricsOffsetPrefix+"b", "-500"); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(store.KeyLyricsOffsetPrefix+"ghost", "100"); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runListLyricsOffsets(st, "a.mp3", "", 0, &out, &errOut); code != 0 || out.String() != "/m/a.mp3\t1500\t+1.5s\n1 lyrics offsets\n" {
		t.Fatalf("lyrics query out=%q", out.String())
	}
	out.Reset()
	if code := runListLyricsOffsetsJSON(st, "ghost", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("lyrics json query code=%d", code)
	}
	var offs []lyricsOffsetJSON
	if err := json.Unmarshal(out.Bytes(), &offs); err != nil || len(offs) != 1 || offs[0].TrackID != "ghost" || offs[0].Path != nil {
		t.Fatalf("lyrics json query = %+v err=%v", offs, err)
	}
	out.Reset()
	if code := runListLyricsOffsetsJSON(st, "b", "offset", 1, &out, &errOut); code != 0 {
		t.Fatalf("lyrics json b code=%d", code)
	}
	offs = nil
	if err := json.Unmarshal(out.Bytes(), &offs); err != nil || len(offs) != 1 || offs[0].TrackID != "b" {
		t.Fatalf("lyrics json b = %+v err=%v", offs, err)
	}

	// Quoted phrases and field prefixes; lyrics offsets match path OR ID.
	if _, err := st.CreatePlaylist("Road Mix"); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runListPlaylists(st, `"late night"`, "", 0, &out, &errOut); code != 0 || out.String() != "Late Night\t0\n" {
		t.Fatalf("phrase playlist query code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := runListPlaylists(st, "s:road", "", 0, &out, &errOut); code != 0 || out.String() != "Road\t1\nRoad Mix\t0\n" {
		t.Fatalf("prefix playlist query code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := runListLyricsOffsetsJSON(st, "s:ghost", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("lyrics prefix query code=%d", code)
	}
	offs = nil
	if err := json.Unmarshal(out.Bytes(), &offs); err != nil || len(offs) != 1 || offs[0].TrackID != "ghost" {
		t.Fatalf("lyrics prefix query = %+v err=%v", offs, err)
	}
	// A term matching the track ID only (not the path) still hits.
	out.Reset()
	if code := runListLyricsOffsetsJSON(st, "t:a", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("lyrics id query code=%d", code)
	}
	offs = nil
	if err := json.Unmarshal(out.Bytes(), &offs); err != nil || len(offs) == 0 {
		t.Fatalf("lyrics id query = %+v err=%v", offs, err)
	}
	foundA := false
	for _, o := range offs {
		if o.TrackID == "a" {
			foundA = true
		}
	}
	if !foundA {
		t.Fatalf("lyrics id query missing track a: %+v", offs)
	}

	// Duplicate report query + limit on a fresh store.
	dup, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = dup.Close() })
	mk := []library.Track{
		{ID: "x1", Path: "/d/x1.mp3", Title: "Song", Artist: "X", Album: "M", FileFormat: "MP3"},
		{ID: "x2", Path: "/d/x2.flac", Title: "Song", Artist: "X", Album: "M", FileFormat: "FLAC"},
		{ID: "y1", Path: "/d/y1.mp3", Title: "Song", Artist: "Y", Album: "M", FileFormat: "MP3"},
		{ID: "y2", Path: "/d/y2.flac", Title: "Song", Artist: "Y", Album: "M", FileFormat: "FLAC"},
	}
	for i := range mk {
		if err := dup.UpsertTrack(mk[i], int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	out.Reset()
	if code := runDuplicateReport(dup, "s:X", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("dup query code=%d", code)
	}
	if !strings.Contains(out.String(), "X\tM\tSong\t2\t") || strings.Contains(out.String(), "Y\tM") || !strings.HasSuffix(out.String(), "1 duplicate groups\n") {
		t.Fatalf("dup query out=%q", out.String())
	}
	out.Reset()
	if code := runDuplicateReportJSON(dup, "", "", 1, &out, &errOut); code != 0 {
		t.Fatalf("dup json limit code=%d", code)
	}
	var groups []duplicateReportJSONGroup
	if err := json.Unmarshal(out.Bytes(), &groups); err != nil || len(groups) != 1 || groups[0].Artist != "X" {
		t.Fatalf("dup json limit = %+v err=%v", groups, err)
	}

	// Scrobble export limit.
	t1 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := st.RecordPlayAt("c", t1.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("a", t1); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("b", t1.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runScrobbleExport(st, "", 2, 0, &out, &errOut); code != 0 {
		t.Fatalf("scrobble limit code=%d", code)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 || !strings.HasSuffix(out.String(), "2 plays\n") || !strings.Contains(out.String(), t1.Format(time.RFC3339)) {
		t.Fatalf("scrobble limit out=%q", out.String())
	}
	out.Reset()
	if code := runScrobbleExportJSON(st, "", 1, 0, &out, &errOut); code != 0 {
		t.Fatalf("scrobble json limit code=%d", code)
	}
	var sc []scrobbleJSONEntry
	if err := json.Unmarshal(out.Bytes(), &sc); err != nil || len(sc) != 1 || sc[0].Title != "Alpha" {
		t.Fatalf("scrobble json limit = %+v err=%v", sc, err)
	}
}
