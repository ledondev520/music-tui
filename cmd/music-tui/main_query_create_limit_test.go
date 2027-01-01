package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/store"
)

func TestParseArgsCreatePlaylistQuery(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--create-playlist", "Road", "--query", "t:alp"},
		{"--create-playlist", "Road", "--query", "s:X", "--dry-run"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || cli.createPlaylist != "Road" || cli.exportQuery == "" {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--create-playlist <name>") || !strings.Contains(out.String(), "--query <query>") {
		t.Fatalf("help missing create/query text")
	}
	for _, args := range [][]string{
		{"--create-playlist", "Road", "--track", "/m/a.mp3", "--query", "s:X"},
		{"--create-playlist", "Road", "--query", " "},
		{"--create-playlist", "Road", "--query", ""},
		{"--create-playlist", "Road", "--query", "s:X", "--stats"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunCreatePlaylistQuery(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	if code := runCreatePlaylist(st, "Road", nil, "t:alp", "", 0, false, &out, &errOut); code != 0 || out.String() != "Created playlist Road (2) (1 tracks)\n" {
		t.Fatalf("code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	pls, err := st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	var roadID string
	for _, pl := range pls {
		if pl.Name == "Road (2)" {
			roadID = pl.ID
		}
	}
	if roadID == "" {
		t.Fatalf("Road (2) not created: %+v", pls)
	}
	tracks, err := st.GetPlaylistTracks(roadID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 1 || tracks[0].ID != "a" {
		t.Fatalf("tracks = %+v", tracks)
	}
	// Duplicate name gets a numeric suffix; dry-run does not write anything.
	out.Reset()
	if code := runCreatePlaylist(st, "Road", nil, "s:X", "", 0, true, &out, &errOut); code != 0 || out.String() != "Would create playlist Road (3) (1 tracks)\n" {
		t.Fatalf("dry-run code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	pls2, _ := st.GetPlaylists()
	if len(pls2) != len(pls) {
		t.Fatalf("dry-run changed playlists: %+v", pls2)
	}
	// No match creates an empty playlist.
	out.Reset()
	if code := runCreatePlaylist(st, "Empty", nil, "zzz", "", 0, false, &out, &errOut); code != 0 || out.String() != "Created playlist Empty (0 tracks)\n" {
		t.Fatalf("empty code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	// Reserved name rejected.
	out.Reset()
	if code := runCreatePlaylist(st, "favorites", nil, "t:alp", "", 0, false, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("reserved code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
}

func TestParseArgsListLimit(t *testing.T) {
	var out, errOut bytes.Buffer
	accepted := [][]string{
		{"--list-tracks", "--limit", "1"},
		{"--list-tracks-json", "--limit", "2"},
		{"--search", "s:X", "--limit", "1"},
		{"--search-json", "s:X", "--limit", "1"},
		{"--queue-tracks", "--limit", "1"},
		{"--queue-json", "--limit", "1"},
		{"--playlist-tracks", "Road", "--limit", "1"},
		{"--playlist-tracks-json", "Road", "--limit", "1"},
		{"--list-tracks", "--sort-by", "title", "--limit", "1", "--export-out", "/tmp/one.m3u"},
	}
	for _, args := range accepted {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || cli.historyLimit <= 0 {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	accepted2 := [][]string{
		{"--search-queue", "x", "--limit", "2"},
	}
	for _, args := range accepted2 {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || cli.historyLimit != 2 {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	rejected := [][]string{
		{"--search-queue", "x", "--limit", "0"},
		{"--export-playlist", "Road", "--limit", "2", "--stats"},
		{"--list-tracks", "--limit", "0"},
		{"--search", "x", "--limit", "-3"},
		{"--list-tracks", "--limit", "1", "--stats"},
	}
	for _, args := range rejected {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunListModesLimit(t *testing.T) {
	st, road := seedPlaylistCLIStore(t)
	for i, id := range []string{"a", "b", "c"} {
		if err := st.AddTrackToPlaylist(road.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.SetSetting(store.KeyQueueIDs, `["a","b","c"]`); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runListTracks(st, "", false, false, "", "", 1, false, &out, &errOut); code != 0 || !strings.HasSuffix(out.String(), "1 tracks\n") || len(strings.Split(strings.TrimRight(out.String(), "\n"), "\n")) != 2 {
		t.Fatalf("list limit code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := runListTracksJSON(st, "", "", 2, &out, &errOut); code != 0 {
		t.Fatalf("list json code=%d", code)
	}
	var arr []playlistTrackJSON
	if err := json.Unmarshal(out.Bytes(), &arr); err != nil || len(arr) != 2 {
		t.Fatalf("list json arr=%+v err=%v", arr, err)
	}
	// Sorted then limited export writes only the first track.
	dir := t.TempDir()
	m3u := filepath.Join(dir, "one.m3u")
	out.Reset()
	if code := runListTracks(st, m3u, false, false, "", "title", 1, false, &out, &errOut); code != 0 || out.String() != "Exported 1 tracks to "+m3u+"\n" {
		t.Fatalf("export code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	data, err := os.ReadFile(m3u)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(data), "#EXTINF") != 1 || !strings.Contains(string(data), "Alpha") {
		t.Fatalf("m3u = %q", string(data))
	}
	// Search text and JSON.
	out.Reset()
	if code := runSearchTracks(st, "s:X", false, false, "", 1, &out, &errOut); code != 0 || !strings.HasSuffix(out.String(), "Matched 1 tracks\n") {
		t.Fatalf("search limit code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := runSearchJSON(st, "s:X", "", 1, &out, &errOut); code != 0 {
		t.Fatalf("search json code=%d", code)
	}
	var sarr []searchJSONTrack
	if err := json.Unmarshal(out.Bytes(), &sarr); err != nil || len(sarr) != 1 {
		t.Fatalf("search json=%+v err=%v", sarr, err)
	}
	// Queue text and JSON.
	out.Reset()
	if code := runQueueTracksList(st, "", "", 2, &out, &errOut); code != 0 || !strings.HasSuffix(out.String(), "2 tracks\n") {
		t.Fatalf("queue text code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := runQueueJSON(st, "", "", 1, &out, &errOut); code != 0 {
		t.Fatalf("queue json code=%d", code)
	}
	var qarr []map[string]any
	if err := json.Unmarshal(out.Bytes(), &qarr); err != nil || len(qarr) != 1 {
		t.Fatalf("queue json=%+v err=%v", qarr, err)
	}
	// Playlist text and JSON limited after query filtering.
	out.Reset()
	if code := runPlaylistTracks(st, "Road", "", "", "", 2, false, false, false, &out, &errOut); code != 0 || !strings.HasSuffix(out.String(), "2 tracks\n") {
		t.Fatalf("playlist text code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := runPlaylistTracksJSON(st, "Road", "", "", 1, &out, &errOut); code != 0 {
		t.Fatalf("playlist json code=%d", code)
	}
	var parr []playlistTrackJSON
	if err := json.Unmarshal(out.Bytes(), &parr); err != nil || len(parr) != 1 || parr[0].ID != "a" {
		t.Fatalf("playlist json=%+v err=%v", parr, err)
	}
	// Larger than available keeps everything.
	out.Reset()
	if code := runPlaylistTracks(st, "Road", "", "", "", 99, false, false, false, &out, &errOut); code != 0 || !strings.HasSuffix(out.String(), "3 tracks\n") {
		t.Fatalf("playlist over limit code=%d out=%q", code, out.String())
	}
}

func TestParseArgsSortReadLists(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--search", "s:X", "--sort-by", "title"},
		{"--search-json", "s:X", "--sort-by", "duration"},
		{"--search", "s:X", "--sort-by", "title", "--export-out", "/tmp/s.m3u"},
		{"--playlist-tracks", "Road", "--sort-by", "title"},
		{"--playlist-tracks-json", "Road", "--sort-by", "album"},
		{"--playlist-tracks", "Road", "--query", "s:X", "--sort-by", "title", "--limit", "1"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || cli.sortBy == "" {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--search", "x", "--sort-by", "nope"},
		{"--search-queue", "x", "--sort-by", "nope"},
		{"--playlist-tracks", "Road", "--sort-by", "nope"},
		{"--export-queue", "/tmp/q.m3u", "--sort-by", "title", "--stats"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunSortReadLists(t *testing.T) {
	st := seedRoadQueryStore(t)
	pls, _ := st.GetPlaylists()
	var roadID string
	for _, pl := range pls {
		if pl.Name == "Road" {
			roadID = pl.ID
		}
	}
	if err := st.ReorderPlaylist(roadID, []string{"c", "b", "a"}); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	// Search sorted by title: Alpha, Beta (X and Y artists).
	if code := runSearchTracks(st, "a", false, false, "title", 0, &out, &errOut); code != 0 || !strings.HasSuffix(out.String(), "Matched 3 tracks\n") {
		t.Fatalf("search sort code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 4 || !strings.Contains(lines[0], "\tAlpha\t") || !strings.Contains(lines[1], "\tBeta\t") || !strings.Contains(lines[2], "\tGamma\t") {
		t.Fatalf("search sort lines=%q", lines)
	}
	// Sort then limit keeps the first title.
	out.Reset()
	if code := runSearchTracks(st, "a", false, false, "title", 1, &out, &errOut); code != 0 || !strings.HasSuffix(out.String(), "Matched 1 tracks\n") || !strings.Contains(out.String(), "\tAlpha\t") {
		t.Fatalf("search sort limit out=%q", out.String())
	}
	// JSON sorted.
	out.Reset()
	if code := runSearchJSON(st, "a", "title", 0, &out, &errOut); code != 0 {
		t.Fatalf("search json code=%d", code)
	}
	var sarr []searchJSONTrack
	if err := json.Unmarshal(out.Bytes(), &sarr); err != nil || len(sarr) < 2 || sarr[0].Title != "Alpha" || sarr[1].Title != "Beta" {
		t.Fatalf("search json=%+v err=%v", sarr, err)
	}
	// Export M3U sorted then limit.
	dir := t.TempDir()
	m3u := filepath.Join(dir, "s.m3u")
	out.Reset()
	if code := runSearchExport(st, "a", m3u, false, false, "title", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("search export code=%d", code)
	}
	data, _ := os.ReadFile(m3u)
	if strings.Count(string(data), "#EXTINF") != 3 || !strings.Contains(string(data), "Alpha") {
		t.Fatalf("m3u=%q", string(data))
	}
	// Playlist tracks: default order is c,b,a (added earlier via seedRoadQueryStore
	// as a,b,c; after reorder it's c,b,a). Sorted by title -> Alpha,Beta,Gamma.
	out.Reset()
	if code := runPlaylistTracks(st, "Road", "", "", "title", 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("playlist sort code=%d", code)
	}
	plines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(plines) != 4 || !strings.Contains(plines[0], "\tAlpha\t") || !strings.Contains(plines[1], "\tBeta\t") || !strings.Contains(plines[2], "\tGamma\t") {
		t.Fatalf("playlist sort lines=%q", plines)
	}
	out.Reset()
	if code := runPlaylistTracksJSON(st, "Road", "", "title", 2, &out, &errOut); code != 0 {
		t.Fatalf("playlist json code=%d", code)
	}
	var parr []playlistTrackJSON
	if err := json.Unmarshal(out.Bytes(), &parr); err != nil || len(parr) != 2 || parr[0].ID != "a" || parr[1].ID != "b" {
		t.Fatalf("playlist json=%+v err=%v", parr, err)
	}
	// Original playlist order unchanged.
	tracks, _ := st.GetPlaylistTracks(roadID)
	if len(tracks) != 3 || tracks[0].ID != "c" {
		t.Fatalf("playlist order modified: %+v", tracks)
	}
}

func TestParseArgsListQueueQuerySort(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--list-tracks", "--query", "t:alp"},
		{"--list-tracks-json", "--query", "t:alp", "--sort-by", "title", "--limit", "1"},
		{"--list-tracks", "--query", "t:alp", "--export-out", "/tmp/one.m3u"},
		{"--queue-tracks", "--query", "s:X"},
		{"--queue-json", "--query", "s:X", "--sort-by", "title", "--limit", "2"},
		{"--queue-tracks", "--sort-by", "title"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--list-tracks", "--query", " "},
		{"--list-tracks-json", "--query", ""},
		{"--queue-tracks", "--query", " "},
		{"--queue-tracks", "--sort-by", "nope"},
		{"--queue-json", "--query", "x", "--stats"},
		{"--queue-json", "--query", "x", "--sort-by", "title", "--stats"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunListQueueQuerySort(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	// Queue: Beta (library), ghost (missing), Alpha (library).
	if err := st.SetSetting(store.KeyQueueIDs, `["b","ghost","a"]`); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	// --list-tracks --query filters by shared semantics.
	if code := runListTracks(st, "", false, false, "t:alp", "", 0, false, &out, &errOut); code != 0 || out.String() != "X\tAlpha\t/m/a.mp3\n1 tracks\n" {
		t.Fatalf("list query out=%q err=%q", out.String(), errOut.String())
	}
	// --list-tracks-json query + sort + limit.
	out.Reset()
	if code := runListTracksJSON(st, "s:", "title", 2, &out, &errOut); code != 0 {
		t.Fatalf("list json code=%d", code)
	}
	var arr []playlistTrackJSON
	if err := json.Unmarshal(out.Bytes(), &arr); err != nil || len(arr) != 2 || arr[0].ID != "a" || arr[1].ID != "b" {
		t.Fatalf("list json=%+v err=%v", arr, err)
	}
	// --list-tracks --query with export writes only matches.
	dir := t.TempDir()
	m3u := filepath.Join(dir, "one.m3u")
	out.Reset()
	if code := runListTracks(st, m3u, false, false, "t:alp", "", 0, false, &out, &errOut); code != 0 || out.String() != "Exported 1 tracks to "+m3u+"\n" {
		t.Fatalf("export out=%q err=%q", out.String(), errOut.String())
	}
	data, _ := os.ReadFile(m3u)
	if strings.Count(string(data), "#EXTINF") != 1 || !strings.Contains(string(data), "Alpha") {
		t.Fatalf("m3u=%q", string(data))
	}
	// Queue text filtered: only Beta (b) matches s:Y; ghost dropped.
	out.Reset()
	if code := runQueueTracksList(st, "s:y", "", 0, &out, &errOut); code != 0 || out.String() != "Y\tBeta\t/m/b.mp3\n1 tracks\n" {
		t.Fatalf("queue query out=%q err=%q", out.String(), errOut.String())
	}
	// Queue JSON filtered: ghost excluded.
	out.Reset()
	if code := runQueueJSON(st, "a", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("queue json code=%d", code)
	}
	var qarr []map[string]any
	if err := json.Unmarshal(out.Bytes(), &qarr); err != nil || len(qarr) != 2 {
		t.Fatalf("queue json=%+v err=%v", qarr, err)
	}
	for _, item := range qarr {
		if m, _ := item["missing"].(bool); m {
			t.Fatalf("filtered queue json contains missing entry: %+v", qarr)
		}
	}
	// Queue sorted by title: present entries reorder within their original slots,
	// missing entry keeps its slot: [a, ghost, b].
	out.Reset()
	if code := runQueueTracksList(st, "", "title", 0, &out, &errOut); code != 0 {
		t.Fatalf("queue sort code=%d", code)
	}
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 3 || !strings.Contains(lines[0], "\tAlpha\t") || !strings.Contains(lines[1], "\tBeta\t") {
		t.Fatalf("queue sorted lines=%q", lines)
	}
	out.Reset()
	if code := runQueueJSON(st, "", "title", 2, &out, &errOut); code != 0 {
		t.Fatalf("queue json sort code=%d", code)
	}
	var sorted []map[string]any
	if err := json.Unmarshal(out.Bytes(), &sorted); err != nil || len(sorted) != 2 || sorted[0]["id"] != "a" || sorted[1]["missing"] != true {
		t.Fatalf("queue json sorted=%+v err=%v", sorted, err)
	}
	// Persisted queue unchanged (read-only).
	raw, _ := st.GetSetting(store.KeyQueueIDs)
	if !strings.Contains(raw, `"b"`) || strings.Index(raw, `"b"`) > strings.Index(raw, `"a"`) {
		t.Fatalf("queue modified: %s", raw)
	}
}

func TestParseArgsExportSortLimit(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--export-playlist", "Road", "--sort-by", "title"},
		{"--export-playlist", "Road", "--limit", "2"},
		{"--export-playlist", "Road", "--export-out", "/tmp/t.m3u", "--query", "t:alp", "--sort-by", "title", "--limit", "1"},
		{"--export-queue", "/tmp/q.m3u", "--sort-by", "title", "--limit", "1"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--export-queue", "/tmp/q.m3u", "--sort-by", "nope"},
		{"--export-playlist", "Road", "--limit", "0"},
		{"--export-playlist", "Road", "--sort-by", "title", "--stats"},
		{"--export-queue", "/tmp/q.m3u", "--limit", "0"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunExportSortLimit(t *testing.T) {
	st := seedRoadQueryStore(t)
	// Reorder Road to Gamma, Beta, Alpha (c, b, a).
	pls, _ := st.GetPlaylists()
	var roadID string
	for _, pl := range pls {
		if pl.Name == "Road" {
			roadID = pl.ID
		}
	}
	if err := st.ReorderPlaylist(roadID, []string{"c", "b", "a"}); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	outPath := filepath.Join(dir, "top.m3u")
	var out, errOut bytes.Buffer
	if code := runExportPlaylist(st, "Road", outPath, "", "title", 2, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 2 tracks to "+outPath+"\n" {
		t.Fatalf("code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	data, _ := os.ReadFile(outPath)
	if strings.Count(string(data), "#EXTINF") != 2 || strings.Index(string(data), "Alpha") > strings.Index(string(data), "Beta") {
		t.Fatalf("m3u=%q", string(data))
	}
	// Query + sort + limit.
	out.Reset()
	if code := runExportPlaylist(st, "Road", outPath, "t:alp", "title", 1, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 1 tracks to "+outPath+"\n" {
		t.Fatalf("query code=%d out=%q", code, out.String())
	}
	data, _ = os.ReadFile(outPath)
	if strings.Count(string(data), "#EXTINF") != 1 || !strings.Contains(string(data), "Alpha") {
		t.Fatalf("m3u=%q", string(data))
	}
	// Queue export: [b, ghost, a] sorted by title -> Alpha, Beta; ghost skipped.
	if err := st.SetSetting(store.KeyQueueIDs, `["b","ghost","a"]`); err != nil {
		t.Fatal(err)
	}
	qPath := filepath.Join(dir, "q.m3u")
	out.Reset()
	if code := runExportQueue(st, qPath, "", false, false, "title", 0, false, &out, &errOut); code != 0 || out.String() != "Exported 2 tracks to "+qPath+"\n" {
		t.Fatalf("queue code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	data, _ = os.ReadFile(qPath)
	if strings.Count(string(data), "#EXTINF") != 2 || strings.Index(string(data), "Alpha") > strings.Index(string(data), "Beta") {
		t.Fatalf("queue m3u=%q", string(data))
	}
	out.Reset()
	if code := runExportQueue(st, qPath, "", false, false, "title", 1, false, &out, &errOut); code != 0 || out.String() != "Exported 1 tracks to "+qPath+"\n" {
		t.Fatalf("queue limit code=%d out=%q", code, out.String())
	}
	data, _ = os.ReadFile(qPath)
	if strings.Count(string(data), "#EXTINF") != 1 || !strings.Contains(string(data), "Alpha") {
		t.Fatalf("queue limited m3u=%q", string(data))
	}
	// Search export limit.
	sPath := filepath.Join(dir, "s.m3u")
	out.Reset()
	if code := runSearchExport(st, "a", sPath, false, false, "title", 1, false, &out, &errOut); code != 0 || out.String() != "Exported 1 tracks to "+sPath+"\n" {
		t.Fatalf("search export code=%d out=%q", code, out.String())
	}
	data, _ = os.ReadFile(sPath)
	if strings.Count(string(data), "#EXTINF") != 1 || !strings.Contains(string(data), "Alpha") {
		t.Fatalf("search m3u=%q", string(data))
	}
}

func TestParseArgsExportAllSortLimit(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--export-all-playlists", "--query", "a"},
		{"--export-all-playlists", "--sort-by", "title"},
		{"--export-all-playlists", "--limit", "2"},
		{"--export-all-playlists", "--export-dir", "/tmp/o", "--query", "a", "--sort-by", "title", "--limit", "1", "--absolute"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--export-all-playlists", "--sort-by", "nope"},
		{"--export-all-playlists", "--query", " "},
		{"--export-all-playlists", "--limit", "0"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunExportAllSortLimit(t *testing.T) {
	st := seedRoadQueryStore(t)
	// Reorder Road to Gamma, Beta, Alpha (c, b, a).
	pls, _ := st.GetPlaylists()
	var roadID string
	for _, pl := range pls {
		if pl.Name == "Road" {
			roadID = pl.ID
		}
	}
	if err := st.ReorderPlaylist(roadID, []string{"c", "b", "a"}); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	var out, errOut bytes.Buffer
	if code := runExportAllPlaylists(st, dir, "a", "title", 2, false, false, false, &out, &errOut); code != 0 || !strings.HasPrefix(out.String(), "Exported ") {
		t.Fatalf("code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	entries, _ := os.ReadDir(dir)
	var roadFile string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "Road") {
			roadFile = filepath.Join(dir, e.Name())
		}
	}
	if roadFile == "" {
		t.Fatalf("Road m3u not written: %v", entries)
	}
	data, _ := os.ReadFile(roadFile)
	if strings.Count(string(data), "#EXTINF") != 2 || strings.Index(string(data), "Alpha") > strings.Index(string(data), "Beta") {
		t.Fatalf("road m3u=%q", string(data))
	}
	// Query with no match in any playlist still writes header-only M3Us.
	dir2 := t.TempDir()
	out.Reset()
	if code := runExportAllPlaylists(st, dir2, "zzz", "", 0, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	entries, _ = os.ReadDir(dir2)
	foundHeaderOnly := false
	for _, e := range entries {
		data, _ := os.ReadFile(filepath.Join(dir2, e.Name()))
		if strings.Count(string(data), "#EXTINF") == 0 && strings.HasPrefix(strings.TrimSpace(string(data)), "#EXTM3U") {
			foundHeaderOnly = true
		}
	}
	if !foundHeaderOnly {
		t.Fatalf("expected a header-only M3U for playlists without matches")
	}
}

func TestParseArgsQueuePlaylistQuery(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--queue-playlist", "Road", "--query", "s:X"},
		{"--queue-playlist-next", "Road", "--query", "t:alp", "--dry-run"},
		{"--export-queue", "/tmp/q.m3u", "--query", "s:X"},
		{"--export-queue", "/tmp/q.m3u", "--query", "a", "--sort-by", "title", "--limit", "1"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--queue-playlist", "Road", "--query", " "},
		{"--export-queue", "/tmp/q.m3u", "--query", " "},
		{"--export-queue", "/tmp/q.m3u", "--query", "x", "--stats"},
		{"--queue-playlist-next", "Road", "--query", "x", "--stats"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunQueuePlaylistAndExportQueueQuery(t *testing.T) {
	st := seedRoadQueryStore(t)
	dir := t.TempDir()
	var out, errOut bytes.Buffer
	// Dry-run append: s:X matches only Alpha (a). Queue is empty.
	out.Reset()
	if code := runQueueFromPlaylist(st, "Road", false, "s:X", "", 0, true, &out, &errOut); code != 0 || out.String() != "Would queue 1 tracks from Road\n" {
		t.Fatalf("dry-run code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	raw, _ := st.GetSetting(store.KeyQueueIDs)
	if raw != "" {
		t.Fatalf("dry-run modified queue: %q", raw)
	}
	// Real append: only Alpha queued.
	out.Reset()
	if code := runQueueFromPlaylist(st, "Road", false, "s:X", "", 0, false, &out, &errOut); code != 0 || out.String() != "Queued 1 tracks from Road\n" {
		t.Fatalf("append code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	raw, _ = st.GetSetting(store.KeyQueueIDs)
	if raw != `["a"]` {
		t.Fatalf("queue = %q, want [\"a\"]", raw)
	}
	// Next: inserts the remaining fresh tracks at the front; Alpha already queued is skipped.
	out.Reset()
	if code := runQueueFromPlaylist(st, "Road", true, "", "", 0, false, &out, &errOut); code != 0 || out.String() != "Queued 2 tracks from Road\n" {
		t.Fatalf("next code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	raw, _ = st.GetSetting(store.KeyQueueIDs)
	if raw != `["b","c","a"]` {
		t.Fatalf("queue after next = %q", raw)
	}
	// Export with query s:Y keeps Beta only; ghost entries never appear.
	qPath := filepath.Join(dir, "q.m3u")
	out.Reset()
	if code := runExportQueue(st, qPath, "s:Y", false, false, "", 0, false, &out, &errOut); code != 0 || out.String() != "Exported 1 tracks to "+qPath+"\n" {
		t.Fatalf("export code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	data, _ := os.ReadFile(qPath)
	if strings.Count(string(data), "#EXTINF") != 1 || !strings.Contains(string(data), "Beta") {
		t.Fatalf("q m3u=%q", string(data))
	}
	// Export with query + sort + limit: sorted title -> Alpha then Beta, limit 1.
	out.Reset()
	if code := runExportQueue(st, qPath, "a", false, false, "title", 1, false, &out, &errOut); code != 0 || out.String() != "Exported 1 tracks to "+qPath+"\n" {
		t.Fatalf("export sort code=%d out=%q", code, out.String())
	}
	data, _ = os.ReadFile(qPath)
	if strings.Count(string(data), "#EXTINF") != 1 || !strings.Contains(string(data), "Alpha") {
		t.Fatalf("q sorted m3u=%q", string(data))
	}
}

func TestParseArgsHistoryQuery(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--history", "--query", "s:X"},
		{"--history-json", "--query", "t:alp"},
		{"--top-played", "--query", "s:Y", "--limit", "1"},
		{"--top-played-json", "--query", "a"},
		{"--scrobble-export", "--query", "s:X"},
		{"--scrobble-export-json", "--query", "t:alp"},
		{"--history", "--query", "s:X", "--export-out", "/tmp/h.m3u"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--history", "--query", " "},
		{"--top-played", "--query", "x", "--stats"},
		{"--scrobble-export", "--query", " "},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunHistoryQueryFilter(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i, id := range []string{"a", "b", "c"} {
		if err := st.RecordPlayAt(id, base.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []string{"a", "a", "b"} {
		if err := st.RecordPlay(id); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	if code := runHistory(st, "", "s:X", "", 0, 0, false, false, false, &out, &errOut); code != 0 || !strings.HasSuffix(out.String(), "1 history entries\n") || !strings.Contains(out.String(), "\tAlpha\t") {
		t.Fatalf("history query code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runHistoryJSON(st, "t:bet", "", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("history json code=%d", code)
	}
	var harr []historyJSONEntry
	if err := json.Unmarshal(out.Bytes(), &harr); err != nil || len(harr) != 1 || harr[0].Title != "Beta" {
		t.Fatalf("history json=%+v err=%v", harr, err)
	}
	dir := t.TempDir()
	m3u := filepath.Join(dir, "h.m3u")
	out.Reset()
	if code := runHistory(st, m3u, "s:X", "", 0, 0, false, false, false, &out, &errOut); code != 0 || out.String() != "Exported 1 tracks to "+m3u+"\n" {
		t.Fatalf("history export code=%d out=%q", code, out.String())
	}
	data, _ := os.ReadFile(m3u)
	if strings.Count(string(data), "#EXTINF") != 1 || !strings.Contains(string(data), "Alpha") {
		t.Fatalf("h m3u=%q", string(data))
	}
	// Top played: query s:X keeps Alpha (2 plays); limit 1 still yields 1.
	out.Reset()
	if code := runTopPlayed(st, "", "s:X", "", 1, 0, false, false, false, &out, &errOut); code != 0 || !strings.HasSuffix(out.String(), "1 tracks\n") || !strings.Contains(out.String(), "\tAlpha\t") {
		t.Fatalf("top query code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := runTopPlayedJSON(st, "t:alp", "", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("top json code=%d", code)
	}
	var tarr []topPlayedJSONEntry
	if err := json.Unmarshal(out.Bytes(), &tarr); err != nil || len(tarr) != 1 || tarr[0].Title != "Alpha" {
		t.Fatalf("top json=%+v err=%v", tarr, err)
	}
	// Scrobble export filters to the one history entry for Alpha.
	out.Reset()
	if code := runScrobbleExport(st, "s:X", 0, 0, &out, &errOut); code != 0 || !strings.HasSuffix(out.String(), "1 plays\n") || !strings.Contains(out.String(), "Alpha") {
		t.Fatalf("scrobble code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := runScrobbleExportJSON(st, "t:bet", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("scrobble json code=%d", code)
	}
	var sarr []scrobbleJSONEntry
	if err := json.Unmarshal(out.Bytes(), &sarr); err != nil || len(sarr) != 1 || sarr[0].Title != "Beta" {
		t.Fatalf("scrobble json=%+v err=%v", sarr, err)
	}
}

func TestParseArgsLyricsOffsetsSortLimit(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--list-lyrics-offsets", "--limit", "2"},
		{"--list-lyrics-offsets", "--sort-by", "offset"},
		{"--list-lyrics-offsets-json", "--sort-by", "id", "--limit", "1"},
		{"--list-lyrics-offsets-json", "--sort-by", "path"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--list-lyrics-offsets", "--sort-by", "title"},
		{"--list-lyrics-offsets", "--sort-by", "nope"},
		{"--list-lyrics-offsets-json", "--limit", "0"},
		{"--list-lyrics-offsets", "--sort-by", "offset", "--stats"},
		{"--list-lyrics-offsets", "--limit", "1", "--lyrics-offset", "/m/a.mp3", "--offset-ms", "100"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunLyricsOffsetsSortLimit(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	if err := st.SetSettings(map[string]string{
		store.KeyLyricsOffsetPrefix + "a":     "1500",
		store.KeyLyricsOffsetPrefix + "b":     "-500",
		store.KeyLyricsOffsetPrefix + "c":     "3000",
		store.KeyLyricsOffsetPrefix + "ghost": "0",
	}); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	// Sort by offset: b (-500), ghost (0, orphan), a (1500), c (3000);
	// text mode skips orphans -> b, a, c. Limit 2 -> b, a.
	if code := runListLyricsOffsets(st, "", "offset", 2, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	want := "/m/b.mp3\t-500\t-0.5s\n/m/a.mp3\t1500\t+1.5s\n2 lyrics offsets\n"
	if out.String() != want {
		t.Fatalf("offset sorted = %q, want %q", out.String(), want)
	}
	// Sort by id: a, b, c, ghost; limit 3 drops ghost in JSON too.
	out.Reset()
	if code := runListLyricsOffsetsJSON(st, "", "id", 3, &out, &errOut); code != 0 {
		t.Fatalf("json code=%d stderr=%q", code, errOut.String())
	}
	var got []lyricsOffsetJSON
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if len(got) != 3 || got[0].TrackID != "a" || got[1].TrackID != "b" || got[2].TrackID != "c" {
		t.Fatalf("json = %+v", got)
	}
	// Default (blank / path) order with limit 1.
	out.Reset()
	if code := runListLyricsOffsets(st, "", "", 1, &out, &errOut); code != 0 || out.String() != "/m/a.mp3\t1500\t+1.5s\n1 lyrics offsets\n" {
		t.Fatalf("default limit out=%q err=%q", out.String(), errOut.String())
	}
	// Offset sort without limit in JSON keeps orphans last by offset 0.
	out.Reset()
	if code := runListLyricsOffsetsJSON(st, "", "offset", 0, &out, &errOut); code != 0 {
		t.Fatalf("json offset code=%d", code)
	}
	got = nil
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || len(got) != 4 || got[0].TrackID != "b" || got[1].TrackID != "ghost" || got[2].TrackID != "a" || got[3].TrackID != "c" {
		t.Fatalf("json offset = %+v err=%v", got, err)
	}
}

func TestParseArgsListPlaylistsSortLimit(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--list-playlists", "--limit", "1"},
		{"--list-playlists", "--sort-by", "tracks"},
		{"--list-playlists-json", "--sort-by", "name", "--limit", "2"},
		{"--list-playlists-json", "--sort-by", "duration"},
		{"--list-playlists", "--sort-by", "added"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--list-playlists", "--sort-by", "nope"},
		{"--list-playlists", "--sort-by", "title"},
		{"--list-playlists-json", "--limit", "0"},
		{"--list-playlists", "--sort-by", "name", "--stats"},
		{"--list-playlists", "--limit", "1", "--list-playlists-json"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunListPlaylistsSortLimit(t *testing.T) {
	st, road := seedPlaylistCLIStore(t)
	// Road is the seeded playlist; add two tracks to Road and ensure Favorites exists with one track.
	if err := st.AddTrackToPlaylist(road.ID, "a", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(road.ID, "b", 1); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(road.ID, "c", 2); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreatePlaylist("Alpha"); err != nil {
		t.Fatal(err)
	}
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "a", 0); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	// Sort by tracks desc: Road (3), Favorites (1), Alpha (0).
	if code := runListPlaylists(st, "", "tracks", 2, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	want := "Road\t3\nFavorites\t1\n"
	if out.String() != want {
		t.Fatalf("tracks sort = %q, want %q", out.String(), want)
	}
	// Name sort: Favorites first, then Alpha, Road.
	out.Reset()
	if code := runListPlaylists(st, "", "name", 0, &out, &errOut); code != 0 {
		t.Fatalf("name code=%d", code)
	}
	want = "Favorites\t1\nAlpha\t0\nRoad\t3\n"
	if out.String() != want {
		t.Fatalf("name sort = %q, want %q", out.String(), want)
	}
	// Default order: Favorites first then creation order Road, Alpha.
	out.Reset()
	if code := runListPlaylists(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("default code=%d", code)
	}
	want = "Favorites\t1\nRoad\t3\nAlpha\t0\n"
	if out.String() != want {
		t.Fatalf("default = %q, want %q", out.String(), want)
	}
	// JSON sorted by name with limit 2.
	out.Reset()
	if code := runListPlaylistsJSON(st, "", "name", 2, &out, &errOut); code != 0 {
		t.Fatalf("json code=%d", code)
	}
	var got []playlistJSON
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || len(got) != 2 || got[0].Name != "Favorites" || got[1].Name != "Alpha" {
		t.Fatalf("json = %+v err=%v", got, err)
	}
	// Duration sort with equal durations keeps the stable display order.
	out.Reset()
	if code := runListPlaylistsJSON(st, "", "duration", 1, &out, &errOut); code != 0 {
		t.Fatalf("duration code=%d", code)
	}
	got = nil
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || len(got) != 1 || got[0].Name != "Favorites" {
		t.Fatalf("duration json = %+v err=%v", got, err)
	}
	// Added sort returns the creation order with Favorites first (same timestamp ties are stable).
	out.Reset()
	if code := runListPlaylists(st, "", "added", 0, &out, &errOut); code != 0 || out.String() != "Favorites\t1\nRoad\t3\nAlpha\t0\n" {
		t.Fatalf("added code=%d out=%q", code, out.String())
	}
	// Default JSON limit 1 keeps Favorites.
	out.Reset()
	if code := runListPlaylistsJSON(st, "", "", 1, &out, &errOut); code != 0 {
		t.Fatalf("default json code=%d", code)
	}
	got = nil
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || len(got) != 1 || got[0].Name != "Favorites" || !got[0].Favorites {
		t.Fatalf("default json = %+v err=%v", got, err)
	}
}
