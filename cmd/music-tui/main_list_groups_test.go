package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func seedListGroupsStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "groups.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	for i, tr := range []library.Track{
		{ID: "a1", Path: "/m/a1.mp3", Title: "One", Artist: "Miles", Album: "Kind", FileFormat: "MP3", Duration: 2 * time.Minute},
		{ID: "a2", Path: "/m/a2.flac", Title: "Two", Artist: "Miles", Album: "Kind", FileFormat: "FLAC", Duration: 3 * time.Minute},
		{ID: "b1", Path: "/m/b1.wav", Title: "Three", Artist: "Bill", Album: "Portrait", FileFormat: "WAV", Duration: 90 * time.Second},
		{ID: "c1", Path: "/m/c1.mp3", Title: "Four", Artist: "Miles", Album: "Someday", FileFormat: "MP3", Duration: time.Minute},
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	return st
}

func TestParseArgsListAlbumsArtists(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, tc := range []struct {
		args []string
		get  func(cliArgs) bool
	}{
		{[]string{"--list-albums"}, func(c cliArgs) bool { return c.listAlbums }},
		{[]string{"--list-albums-json", "--sort-by", "tracks", "--limit", "1"}, func(c cliArgs) bool { return c.listAlbumsJSON && c.sortBy == "tracks" && c.historyLimit == 1 }},
		{[]string{"--list-artists", "--query", "miles"}, func(c cliArgs) bool { return c.listArtists && c.exportQuery == "miles" }},
		{[]string{"--list-artists-json", "--sort-by", "albums"}, func(c cliArgs) bool { return c.listArtistsJSON && c.sortBy == "albums" }},
	} {
		cli := parseArgsFull(tc.args, &out, &errOut)
		if !cli.run || cli.code != 0 || !tc.get(cli) {
			t.Fatalf("%v: cli = %+v stderr=%q", tc.args, cli, errOut.String())
		}
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--list-albums ", "--list-albums-json", "--list-artists ", "--list-artists-json"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %q", want)
		}
	}
	for _, args := range [][]string{
		{"--list-albums", "--sort-by", "name"},
		{"--list-artists", "--sort-by", "artist"},
		{"--list-artists", "--limit", "-1"},
		{"--list-artists", "--query", " "},
		{"--list-albums", "--stats"},
		{"--list-albums", "--list-artists"},
		{"--list-albums-json", "--list-albums"},
		{"--list-artists-json", "--list-albums-json"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunListAlbumsAndArtists(t *testing.T) {
	st := seedListGroupsStore(t)
	var out, errOut bytes.Buffer
	if code := runListAlbums(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("albums code=%d err=%q", code, errOut.String())
	}
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 4 || lines[3] != "3 albums" {
		t.Fatalf("albums lines = %q", lines)
	}
	if lines[0] != "Bill\tPortrait\t1\t90000\tWAV" {
		t.Fatalf("first album = %q", lines[0])
	}
	// Miles Kind: 2 tracks, 300000 ms, best FLAC.
	found := false
	for _, ln := range lines {
		if ln == "Miles\tKind\t2\t300000\tFLAC" {
			found = true
		}
	}
	if !found {
		t.Fatalf("Kind album missing: %q", lines)
	}
	// Sort by tracks descending + limit 1, JSON.
	out.Reset()
	if code := runListAlbumsJSON(st, "", "tracks", 1, &out, &errOut); code != 0 {
		t.Fatalf("albums json code=%d err=%q", code, errOut.String())
	}
	var albums []albumListGroup
	if err := json.Unmarshal(out.Bytes(), &albums); err != nil {
		t.Fatal(err)
	}
	if len(albums) != 1 || albums[0].Album != "Kind" || albums[0].Tracks != 2 || albums[0].BestFormat != "FLAC" || albums[0].DurationMs != 300000 {
		t.Fatalf("albums json = %+v", albums)
	}
	// Query filter on album name.
	out.Reset()
	if code := runListAlbums(st, "kind", "", 0, &out, &errOut); code != 0 || !strings.HasSuffix(out.String(), "1 albums\n") || strings.Contains(out.String(), "Portrait") {
		t.Fatalf("filtered albums = %q", out.String())
	}
	// Artists: Bill then Miles, Miles has 2 albums / 3 tracks.
	out.Reset()
	if code := runListArtists(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("artists code=%d err=%q", code, errOut.String())
	}
	lines = strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 3 || lines[0] != "Bill\t1\t1\t90000" || lines[1] != "Miles\t2\t3\t360000" || lines[2] != "2 artists" {
		t.Fatalf("artist lines = %q", lines)
	}
	out.Reset()
	if code := runListArtistsJSON(st, "", "albums", 0, &out, &errOut); code != 0 {
		t.Fatalf("artists json code=%d err=%q", code, errOut.String())
	}
	var artists []artistListGroup
	if err := json.Unmarshal(out.Bytes(), &artists); err != nil {
		t.Fatal(err)
	}
	if len(artists) != 2 || artists[0].Artist != "Miles" || artists[0].Albums != 2 || artists[1].Artist != "Bill" {
		t.Fatalf("artists json = %+v", artists)
	}
	// Query on member album name filters artists; JSON empty is [].
	out.Reset()
	if code := runListArtists(st, "someday", "", 0, &out, &errOut); code != 0 || !strings.HasPrefix(out.String(), "Miles\t") || !strings.HasSuffix(out.String(), "1 artists\n") {
		t.Fatalf("filtered artists = %q", out.String())
	}
	out.Reset()
	if code := runListArtistsJSON(st, "zzz", "", 0, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("empty artists json = %q", out.String())
	}
	// Empty library.
	empty, err := store.Open(filepath.Join(t.TempDir(), "empty.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = empty.Close() }()
	out.Reset()
	if code := runListAlbumsJSON(empty, "", "", 0, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("empty albums json = %q", out.String())
	}
	out.Reset()
	if code := runListAlbums(empty, "", "", 0, &out, &errOut); code != 0 || out.String() != "0 albums\n" {
		t.Fatalf("empty albums = %q", out.String())
	}
	out.Reset()
	if code := runListArtists(empty, "", "", 0, &out, &errOut); code != 0 || out.String() != "0 artists\n" {
		t.Fatalf("empty artists = %q", out.String())
	}
}
