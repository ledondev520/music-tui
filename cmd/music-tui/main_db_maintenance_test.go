package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"strings"
	"testing"
)

func TestParseArgsDBMaintenance(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--db-orphans"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.dbOrphans {
		t.Fatalf("db-orphans cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--db-orphans-json"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.dbOrphansJSON {
		t.Fatalf("db-orphans-json cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--prune-orphans", "--dry-run"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.pruneOrphans || !cli.dryRun {
		t.Fatalf("prune-orphans dry cli = %+v", cli)
	}
	cli = parseArgsFull([]string{"--vacuum-db"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.vacuumDB {
		t.Fatalf("vacuum-db cli = %+v", cli)
	}
	out.Reset()
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	for _, want := range []string{"--db-orphans ", "--db-orphans-json", "--prune-orphans", "--vacuum-db"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %q", want)
		}
	}
	for _, args := range [][]string{
		{"--db-orphans", "--db-orphans-json"},
		{"--prune-orphans", "--vacuum-db"},
		{"--vacuum-db", "--stats"},
		{"--db-orphans", "--check-db"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunDBMaintenance(t *testing.T) {
	st, pl := seedPlaylistCLIStore(t)
	if err := st.AddTrackToPlaylist(pl.ID, "a", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlay("a"); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting("lyrics_offset.a", "500"); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runDBOrphans(st, false, &out, &errOut); code != 0 || out.String() != "No orphan rows\n" {
		t.Fatalf("clean orphans: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runPruneOrphans(st, false, &out, &errOut); code != 0 || out.String() != "No orphan rows\n" {
		t.Fatalf("clean prune: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	// Insert orphan rows directly in each table.
	insertOrphans := func() {
		t.Helper()
		raw, err := sql.Open("sqlite3", st.Path())
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = raw.Close() }()
		stmts := []string{
			`INSERT INTO playlist_tracks(playlist_id, track_id, position) VALUES ('` + pl.ID + `', 'gone1', 9)`,
			`INSERT INTO play_history(track_id, played_at) VALUES ('gone2', 1)`,
			`INSERT INTO play_history(track_id, played_at) VALUES ('gone2', 2)`,
			`INSERT INTO track_stats(track_id, play_count, last_played_at) VALUES ('gone3', 4, 3)`,
			`INSERT INTO play_log(track_id, played_at) VALUES ('gone4', 4)`,
			`INSERT INTO settings(key, value) VALUES ('lyrics_offset.gone5', '100')`,
		}
		for _, q := range stmts {
			if _, err := raw.Exec(q); err != nil {
				t.Fatal(err)
			}
		}
	}
	insertOrphans()
	// Read-only inspection reports the six orphan rows.
	out.Reset()
	if code := runDBOrphans(st, false, &out, &errOut); code != 0 {
		t.Fatalf("orphans code=%d err=%q", code, errOut.String())
	}
	want := "Playlist tracks: 1\nHistory: 2\nPlay stats: 1\nPlay log: 1\nLyrics offsets: 1\n6 orphan rows\n"
	if out.String() != want {
		t.Fatalf("orphans out = %q, want %q", out.String(), want)
	}
	// JSON output.
	out.Reset()
	if code := runDBOrphans(st, true, &out, &errOut); code != 0 {
		t.Fatalf("orphans json code=%d err=%q", code, errOut.String())
	}
	var got dbOrphansResult
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	wantJSON := dbOrphansResult{PlaylistTracks: 1, PlayHistory: 2, TrackStats: 1, PlayLog: 1, LyricsOffsets: 1, Total: 6}
	if got != wantJSON {
		t.Fatalf("json = %+v, want %+v", got, wantJSON)
	}
	// Dry run keeps the orphans.
	out.Reset()
	if code := runPruneOrphans(st, true, &out, &errOut); code != 0 || out.String() != "Would remove 6 orphan rows\n" {
		t.Fatalf("dry prune: code=%d out=%q", code, out.String())
	}
	rep, err := st.OrphanCounts()
	if err != nil || rep.Total() != 6 {
		t.Fatalf("dry run changed orphans: %+v err=%v", rep, err)
	}
	// Real prune removes exactly the orphans and keeps live data.
	out.Reset()
	if code := runPruneOrphans(st, false, &out, &errOut); code != 0 || out.String() != "Removed 6 orphan rows\n" {
		t.Fatalf("prune: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	rep, _ = st.OrphanCounts()
	if rep.Total() != 0 {
		t.Fatalf("orphans remain: %+v", rep)
	}
	hist, _ := st.HistoryCount()
	if hist != 1 {
		t.Fatalf("history = %d, want 1", hist)
	}
	if raw, _ := st.GetSetting("lyrics_offset.a"); raw != "500" {
		t.Fatalf("live lyrics offset = %q", raw)
	}
	tracks, _ := st.GetPlaylistTracks(pl.ID)
	if len(tracks) != 1 || tracks[0].ID != "a" {
		t.Fatalf("playlist tracks = %+v", tracks)
	}
	// Vacuum dry run and real run.
	out.Reset()
	if code := runVacuumDB(st, true, &out, &errOut); code != 0 || out.String() != "Would vacuum database\n" {
		t.Fatalf("dry vacuum: code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := runVacuumDB(st, false, &out, &errOut); code != 0 || out.String() != "Vacuumed database\n" {
		t.Fatalf("vacuum: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	all, err := st.AllTracks()
	if err != nil || len(all) != 3 {
		t.Fatalf("tracks after vacuum = %d err=%v", len(all), err)
	}
	// Database stays valid after maintenance.
	if msgs, err := st.IntegrityCheck(); err != nil || len(msgs) != 0 {
		t.Fatalf("integrity after maintenance: %v err=%v", msgs, err)
	}
}
