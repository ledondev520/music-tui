package store

import (
	"path/filepath"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

func TestRemoveMissingTracksFromPlaylist(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "pm.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	for i, id := range []string{"a", "b", "c"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/m/" + id + ".mp3", Title: id}, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "b", "c"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	// Simulate a dangling row by inserting a playlist_tracks entry for a
	// deleted track ID directly (foreign keys off in tests) — use raw SQL via
	// PruneMissing on the library instead, which is the real-world path.
	if _, err := st.db.Exec(`DELETE FROM tracks WHERE id = 'b'`); err != nil {
		t.Fatal(err)
	}
	if n, err := st.MissingTrackCount(pl.ID); err != nil || n != 1 {
		t.Fatalf("MissingTrackCount = %d, %v, want 1", n, err)
	}
	removed, err := st.RemoveMissingTracksFromPlaylist(pl.ID)
	if err != nil || removed != 1 {
		t.Fatalf("RemoveMissingTracksFromPlaylist = %d, %v, want 1", removed, err)
	}
	if n, err := st.MissingTrackCount(pl.ID); err != nil || n != 0 {
		t.Fatalf("MissingTrackCount after = %d, %v, want 0", n, err)
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 2 || tracks[0].ID != "a" || tracks[1].ID != "c" {
		t.Fatalf("tracks after = %+v", tracks)
	}
}
