package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func TestListPlaylistsJSONReportsMissingRows(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "plmj.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for i, id := range []string{"a", "ghost", "c"} {
		p := filepath.Join(dir, id+".mp3")
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := st.UpsertTrack(library.Track{ID: id, Path: p, Title: id}, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	road, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "ghost", "c"} {
		if err := st.AddTrackToPlaylist(road.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	db, err := sql.Open("sqlite3", st.Path())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM tracks WHERE id = 'ghost'`); err != nil {
		_ = db.Close()
		t.Fatal(err)
	}
	_ = db.Close()

	var out, errOut bytes.Buffer
	if code := runListPlaylistsJSON(st, "", "", 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d err=%q", code, errOut.String())
	}
	var raw []map[string]any
	if err := json.Unmarshal(out.Bytes(), &raw); err != nil {
		t.Fatalf("json: %v %q", err, out.String())
	}
	found := false
	for _, obj := range raw {
		if obj["id"] == road.ID {
			found = true
			if obj["missing"] != float64(1) || obj["tracks"] != float64(2) {
				t.Fatalf("Road JSON = %v, want missing=1 tracks=2", obj)
			}
		} else if obj["missing"] != float64(0) {
			t.Fatalf("playlist %v missing = %v, want 0", obj["id"], obj["missing"])
		}
	}
	if !found {
		t.Fatalf("Road not in JSON: %s", out.String())
	}
	var typed []playlistJSON
	if err := json.Unmarshal(out.Bytes(), &typed); err != nil || len(typed) != 2 || typed[1].Missing != 1 {
		t.Fatalf("typed JSON = %+v err=%v", typed, err)
	}
	// Text mode output format is unchanged.
	out.Reset()
	if code := runListPlaylists(st, "", "", 0, &out, &errOut); code != 0 || out.String() != "Favorites\t0\nRoad\t2\n" {
		t.Fatalf("text code=%d out=%q", code, out.String())
	}
}
