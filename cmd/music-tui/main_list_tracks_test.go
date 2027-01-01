package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func TestParseArgsListTracks(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--list-tracks"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.listTracks {
		t.Fatalf("cli = %+v stderr=%q", cli, errOut.String())
	}
	cli = parseArgsFull([]string{"--list-tracks-json"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.listTracksJSON {
		t.Fatalf("json cli = %+v stderr=%q", cli, errOut.String())
	}
	cli = parseArgsFull([]string{"--list-tracks", "--export-out", "/tmp/all.m3u", "--absolute"}, &out, &errOut)
	if !cli.run || cli.code != 0 || cli.exportOut != "/tmp/all.m3u" || !cli.absoluteExport {
		t.Fatalf("export cli = %+v stderr=%q", cli, errOut.String())
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--list-tracks-json") || !strings.Contains(out.String(), "--list-tracks") {
		t.Fatalf("help missing --list-tracks flags")
	}
	for _, args := range [][]string{
		{"--list-tracks", "--stats"},
		{"--list-tracks-json", "--list-tracks"},
		{"--list-tracks-json", "--search", "x"},
		{"--list-tracks-json", "--export-out", "/tmp/x.m3u"},
		{"--list-tracks", "--export-out", ""},
		{"--list-tracks-json", "--absolute"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunListTracks(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	if code := runListTracks(st, "", false, false, "", "", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr=%q", code, errOut.String())
	}
	want := "Comp Artist\tGamma\t/m/c.mp3\nX\tAlpha\t/m/a.mp3\nY\tBeta\t/m/b.mp3\n3 tracks\n"
	if out.String() != want {
		t.Fatalf("stdout = %q, want %q", out.String(), want)
	}
	// Export the full library as M3U honouring --absolute.
	dir := t.TempDir()
	m3u := dir + "/all.m3u"
	out.Reset()
	if code := runListTracks(st, m3u, true, false, "", "", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("export code = %d stderr=%q", code, errOut.String())
	}
	if out.String() != "Exported 3 tracks to "+m3u+"\n" {
		t.Fatalf("export stdout = %q", out.String())
	}
	data, err := os.ReadFile(m3u)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "/m/a.mp3\n") || !strings.Contains(string(data), "/m/b.mp3\n") || !strings.Contains(string(data), "/m/c.mp3\n") {
		t.Fatalf("m3u = %q", string(data))
	}
}

func TestRunListTracksJSON(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	if code := runListTracksJSON(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr=%q", code, errOut.String())
	}
	var got []playlistTrackJSON
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("json error: %v\n%s", err, out.String())
	}
	if len(got) != 3 || got[0].ID != "c" || got[0].Artist != "Comp Artist" || got[1].ID != "a" || got[1].Artist != "X" || got[2].ID != "b" {
		t.Fatalf("json = %+v", got)
	}
	// Empty library prints [].
	empty, err := store.Open(filepath.Join(t.TempDir(), "empty.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = empty.Close() })
	out.Reset()
	if code := runListTracksJSON(empty, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("empty code = %d", code)
	}
	if strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("empty json = %q", out.String())
	}
}

func TestListTracksSortBy(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	// Default library order: Comp Artist/Gamma, X/Alpha, Y/Beta.
	// Title sort: Alpha(a), Beta(b), Gamma(c).
	if code := runListTracks(st, "", false, false, "", "title", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr=%q", code, errOut.String())
	}
	want := "X\tAlpha\t/m/a.mp3\nY\tBeta\t/m/b.mp3\nComp Artist\tGamma\t/m/c.mp3\n3 tracks\n"
	if out.String() != want {
		t.Fatalf("title-sorted stdout = %q, want %q", out.String(), want)
	}
	// JSON sorted by title.
	out.Reset()
	if code := runListTracksJSON(st, "", "title", 0, &out, &errOut); code != 0 {
		t.Fatalf("json code = %d stderr=%q", code, errOut.String())
	}
	var got []playlistTrackJSON
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].ID != "a" || got[1].ID != "b" || got[2].ID != "c" {
		t.Fatalf("sorted json = %+v", got)
	}
	// M3U export sorted by title.
	m3u := filepath.Join(t.TempDir(), "sorted.m3u")
	out.Reset()
	if code := runListTracks(st, m3u, false, false, "", "title", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("export code = %d stderr=%q", code, errOut.String())
	}
	data, err := os.ReadFile(m3u)
	if err != nil {
		t.Fatal(err)
	}
	ia := strings.Index(string(data), "/m/a.mp3")
	ib := strings.Index(string(data), "/m/b.mp3")
	ic := strings.Index(string(data), "/m/c.mp3")
	if ia < 0 || ib < 0 || ic < 0 || ia >= ib || ib >= ic {
		t.Fatalf("m3u order wrong: %q", string(data))
	}
}

func TestParseArgsListTracksSortBy(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--list-tracks", "--sort-by", "title"},
		{"--list-tracks-json", "--sort-by", "artist_album"},
		{"--list-tracks", "--sort-by", "title", "--export-out", "/tmp/x.m3u"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || cli.sortBy == "" {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--list-tracks", "--sort-by", "nope"},
		{"--list-tracks-json", "--sort-by", "nope"},
		{"--sort-by", "title", "--stats"},
		{"--sort-by", "title"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunListTracksSortByGenre(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	for i, tr := range []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "Alpha", Artist: "A", Genre: "Rock", FileFormat: "MP3"},
		{ID: "b", Path: "/m/b.mp3", Title: "Beta", Artist: "B", Genre: "", FileFormat: "MP3"},
		{ID: "c", Path: "/m/c.mp3", Title: "Gamma", Artist: "C", Genre: "Jazz", FileFormat: "MP3"},
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	if code := runListTracksJSON(st, "", "genre", 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	var tracks []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(out.Bytes(), &tracks); err != nil {
		t.Fatal(err)
	}
	got := ""
	for _, tr := range tracks {
		got += tr.ID
	}
	if got != "cab" {
		t.Fatalf("genre-sorted list = %q, want cab (Jazz, Rock, missing last)", got)
	}
}
