package store

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	st, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestGetPlaylistsStableOrderForEqualCreatedAt(t *testing.T) {
	st := openTestStore(t)
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	// Insert playlists with identical created_at values as happens when
	// several playlists are created within the same second.
	for _, name := range []string{"Alpha", "Bravo", "Charlie"} {
		id := "same-" + name
		if _, err := st.db.Exec(
			`INSERT INTO playlists(id, name, created_at) VALUES (?, ?, ?)`,
			id, name, 1700000000,
		); err != nil {
			t.Fatalf("insert %s: %v", name, err)
		}
	}
	want := []string{FavoritesPlaylistID, "same-Alpha", "same-Bravo", "same-Charlie"}
	for attempt := 0; attempt < 5; attempt++ {
		pls, err := st.GetPlaylists()
		if err != nil {
			t.Fatal(err)
		}
		if len(pls) != len(want) {
			t.Fatalf("playlists = %d, want %d", len(pls), len(want))
		}
		for i, id := range want {
			if pls[i].ID != id {
				got := make([]string, len(pls))
				for j := range pls {
					got[j] = pls[j].ID
				}
				t.Fatalf("attempt %d order = %v, want %v", attempt, got, want)
			}
		}
	}
}

func TestMoveAndInsertTrack(t *testing.T) {
	st := openTestStore(t)
	for _, id := range []string{"a", "b", "c"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Ordered")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "b", "c"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}

	order := func() string {
		tracks, err := st.GetPlaylistTracks(pl.ID)
		if err != nil {
			t.Fatal(err)
		}
		out := ""
		for _, tr := range tracks {
			out += tr.ID
		}
		return out
	}

	if err := st.MoveTrack(pl.ID, "a", 1); err != nil {
		t.Fatal(err)
	}
	if got := order(); got != "bac" {
		t.Fatalf("after move down = %s, want bac", got)
	}
	if err := st.MoveTrack(pl.ID, "c", -1); err != nil {
		t.Fatal(err)
	}
	if got := order(); got != "bca" {
		t.Fatalf("after move up = %s, want bca", got)
	}
	if err := st.MoveTrack(pl.ID, "b", -1); err != nil {
		t.Fatal(err)
	}
	if got := order(); got != "bca" {
		t.Fatalf("boundary move changed order: %s", got)
	}
	if err := st.MoveTrack(pl.ID, "a", 1); err != nil {
		t.Fatal(err)
	}
	if got := order(); got != "bca" {
		t.Fatalf("boundary move down changed order: %s", got)
	}

	if err := st.RemoveTrackFromPlaylist(pl.ID, "b"); err != nil {
		t.Fatal(err)
	}
	if err := st.InsertTrackAt(pl.ID, "b", 0); err != nil {
		t.Fatal(err)
	}
	if got := order(); got != "bca" {
		t.Fatalf("after undo insert = %s, want bca", got)
	}
	if err := st.InsertTrackAt(pl.ID, "b", 0); err != nil {
		t.Fatal(err)
	}
	if got := order(); got != "bca" {
		t.Fatalf("duplicate insert changed order: %s", got)
	}
}

func TestGetPlaylistsIncludesTrackCounts(t *testing.T) {
	st := openTestStore(t)
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	empty, err := st.CreatePlaylist("Empty")
	if err != nil {
		t.Fatal(err)
	}
	full, err := st.CreatePlaylist("Full")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"track-a", "track-b"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.AddTrackToPlaylist(full.ID, "track-a", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(full.ID, "track-b", 1); err != nil {
		t.Fatal(err)
	}

	pls, err := st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	counts := make(map[string]int, len(pls))
	for _, pl := range pls {
		counts[pl.ID] = pl.TrackCount
	}
	if counts[FavoritesPlaylistID] != 0 {
		t.Errorf("favorites count = %d, want 0", counts[FavoritesPlaylistID])
	}
	if counts[empty.ID] != 0 {
		t.Errorf("empty count = %d, want 0", counts[empty.ID])
	}
	if counts[full.ID] != 2 {
		t.Errorf("full count = %d, want 2", counts[full.ID])
	}

	if err := st.RemoveTrackFromPlaylist(full.ID, "track-a"); err != nil {
		t.Fatal(err)
	}
	pls, err = st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	for _, pl := range pls {
		if pl.ID == full.ID && pl.TrackCount != 1 {
			t.Errorf("full count after remove = %d, want 1", pl.TrackCount)
		}
	}
}

func TestPlaylistCRUDAndCleanup(t *testing.T) {
	st := openTestStore(t)
	if err := st.UpsertTrack(library.Track{ID: "a", Path: "/music/a.mp3", Title: "A"}, 1); err != nil {
		t.Fatal(err)
	}
	pl, err := st.CreatePlaylist("Road Trip")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(pl.ID, "a", 0); err != nil {
		t.Fatal(err)
	}
	if in, err := st.IsTrackInPlaylist(pl.ID, "a"); err != nil || !in {
		t.Fatalf("IsTrackInPlaylist = %v, %v; want true", in, err)
	}
	if in, err := st.IsTrackInPlaylist(pl.ID, "missing"); err != nil || in {
		t.Fatalf("IsTrackInPlaylist missing = %v, %v; want false", in, err)
	}
	if err := st.RenamePlaylist(pl.ID, "Day Trip"); err != nil {
		t.Fatal(err)
	}
	pls, err := st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	renamed := false
	for _, p := range pls {
		if p.ID == pl.ID {
			renamed = p.Name == "Day Trip"
		}
	}
	if !renamed {
		t.Fatalf("playlist not renamed: %+v", pls)
	}
	if err := st.AddTrackToPlaylist(pl.ID, "a", 1); err != nil {
		t.Fatal(err)
	}
	if n, err := st.PlaylistTrackCount(pl.ID); err != nil || n != 1 {
		t.Fatalf("duplicate add count = %d, %v; want 1", n, err)
	}
	if err := st.DeletePlaylist(pl.ID); err != nil {
		t.Fatal(err)
	}
	if n, err := st.PlaylistTrackCount(pl.ID); err != nil || n != 0 {
		t.Fatalf("count after delete = %d, %v; want 0", n, err)
	}
	if in, err := st.IsTrackInPlaylist(pl.ID, "a"); err != nil || in {
		t.Fatalf("IsTrackInPlaylist after delete = %v, %v; want false", in, err)
	}
}

func TestInsertTrackAtNegativeAndOrphan(t *testing.T) {
	st := openTestStore(t)
	for _, id := range []string{"a", "b"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("P")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(pl.ID, "a", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.InsertTrackAt(pl.ID, "b", -5); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(pl.ID, "ghost", 2); err != nil {
		t.Fatal(err)
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 2 || tracks[0].ID != "b" || tracks[1].ID != "a" {
		t.Fatalf("tracks = %+v, want [b a]", tracks)
	}
}

func TestMoveTrackUnknownIDAndEmptyPlaylist(t *testing.T) {
	st := openTestStore(t)
	if err := st.UpsertTrack(library.Track{ID: "nope", Path: "/music/nope.mp3", Title: "nope"}, 1); err != nil {
		t.Fatal(err)
	}
	pl, err := st.CreatePlaylist("Empty")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.MoveTrack(pl.ID, "nope", 1); err != nil {
		t.Fatalf("move in empty playlist: %v", err)
	}
	if err := st.InsertTrackAt(pl.ID, "nope", 0); err != nil {
		t.Fatalf("insert track: %v", err)
	}
	if n, err := st.PlaylistTrackCount(pl.ID); err != nil || n != 1 {
		t.Fatalf("count = %d, %v; want 1", n, err)
	}
}

func TestAddTrackAfterRemoveAppendsUniquePosition(t *testing.T) {
	st := openTestStore(t)
	for _, id := range []string{"a", "b", "c", "d"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("P")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "b", "c"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}

	order := func() string {
		tracks, err := st.GetPlaylistTracks(pl.ID)
		if err != nil {
			t.Fatal(err)
		}
		out := ""
		for _, tr := range tracks {
			out += tr.ID
		}
		return out
	}

	if err := st.RemoveTrackFromPlaylist(pl.ID, "a"); err != nil {
		t.Fatal(err)
	}
	count, _ := st.PlaylistTrackCount(pl.ID)
	if err := st.AddTrackToPlaylist(pl.ID, "d", count); err != nil {
		t.Fatal(err)
	}
	if got := order(); got != "bcd" {
		t.Fatalf("after remove-first + append = %s, want bcd", got)
	}

	// Positions must be unique after the append.
	rows, err := st.db.Query(
		`SELECT position, COUNT(*) FROM playlist_tracks WHERE playlist_id = ? GROUP BY position HAVING COUNT(*) > 1`,
		pl.ID,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var pos, n int
		if err := rows.Scan(&pos, &n); err != nil {
			t.Fatal(err)
		}
		t.Fatalf("duplicate position %d (%d rows)", pos, n)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}

func TestAddTrackAfterRemoveMiddle(t *testing.T) {
	st := openTestStore(t)
	for _, id := range []string{"a", "b", "c", "d"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("P")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "b", "c"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.RemoveTrackFromPlaylist(pl.ID, "b"); err != nil {
		t.Fatal(err)
	}
	count, _ := st.PlaylistTrackCount(pl.ID)
	if err := st.AddTrackToPlaylist(pl.ID, "d", count); err != nil {
		t.Fatal(err)
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, tr := range tracks {
		ids = append(ids, tr.ID)
	}
	if len(ids) != 3 || ids[0] != "a" || ids[1] != "c" || ids[2] != "d" {
		t.Fatalf("order = %v, want [a c d]", ids)
	}
}

func TestOrphanedPlaylistTracksAreNotCountedAndPruned(t *testing.T) {
	st := openTestStore(t)
	for _, id := range []string{"a", "b"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Mix")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(pl.ID, "a", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(pl.ID, "b", 1); err != nil {
		t.Fatal(err)
	}

	// Simulate a track disappearing from the library without pruning.
	if _, err := st.db.Exec(`DELETE FROM tracks WHERE id = 'a'`); err != nil {
		t.Fatal(err)
	}
	pls, err := st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range pls {
		if p.ID == pl.ID && p.TrackCount != 1 {
			t.Fatalf("playlist count = %d, want 1 (orphan excluded)", p.TrackCount)
		}
	}
	if n, err := st.PlaylistTrackCount(pl.ID); err != nil || n != 1 {
		t.Fatalf("PlaylistTrackCount = %d, %v; want 1", n, err)
	}

	// PruneMissing removes the orphaned playlist reference.
	if _, err := st.PruneMissing(map[string]struct{}{"/music/b.mp3": {}}); err != nil {
		t.Fatal(err)
	}
	var refs int
	if err := st.db.QueryRow(`SELECT COUNT(*) FROM playlist_tracks WHERE track_id = 'a'`).Scan(&refs); err != nil {
		t.Fatal(err)
	}
	if refs != 0 {
		t.Fatalf("orphan playlist refs = %d, want 0", refs)
	}
	if in, err := st.IsTrackInPlaylist(pl.ID, "a"); err != nil || in {
		t.Fatalf("IsTrackInPlaylist(orphan) = %v, %v; want false", in, err)
	}
}

func TestPruneMissingCleansOrphanLyricsOffsets(t *testing.T) {
	st := openTestStore(t)
	for _, id := range []string{"a", "b"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: id}, 1); err != nil {
			t.Fatal(err)
		}
		if err := st.SetSetting(KeyLyricsOffsetPrefix+id, "500"); err != nil {
			t.Fatal(err)
		}
	}
	// Unrelated settings must survive.
	if err := st.SetSetting("volume", "1.0000"); err != nil {
		t.Fatal(err)
	}
	// A key for a track that never existed is pruned too.
	if err := st.SetSetting(KeyLyricsOffsetPrefix+"gone", "250"); err != nil {
		t.Fatal(err)
	}

	if _, err := st.PruneMissing(map[string]struct{}{"/music/b.mp3": {}}); err != nil {
		t.Fatal(err)
	}
	if v, _ := st.GetSetting(KeyLyricsOffsetPrefix + "a"); v != "" {
		t.Fatalf("offset for pruned track a = %q, want removed", v)
	}
	if v, _ := st.GetSetting(KeyLyricsOffsetPrefix + "gone"); v != "" {
		t.Fatalf("offset for missing track gone = %q, want removed", v)
	}
	if v, _ := st.GetSetting(KeyLyricsOffsetPrefix + "b"); v != "500" {
		t.Fatalf("offset for remaining track b = %q, want 500", v)
	}
	if v, _ := st.GetSetting("volume"); v != "1.0000" {
		t.Fatalf("unrelated setting volume = %q, want preserved", v)
	}
}

func TestPruneMissingKeepsAllOffsetsWhenNothingPruned(t *testing.T) {
	st := openTestStore(t)
	if err := st.UpsertTrack(library.Track{ID: "a", Path: "/music/a.mp3", Title: "a"}, 1); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(KeyLyricsOffsetPrefix+"a", "-1000"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.PruneMissing(map[string]struct{}{"/music/a.mp3": {}}); err != nil {
		t.Fatal(err)
	}
	if v, _ := st.GetSetting(KeyLyricsOffsetPrefix + "a"); v != "-1000" {
		t.Fatalf("offset = %q, want preserved", v)
	}
}

func TestUndoInsertAfterRepeatedRemovalsKeepsDisplayOrder(t *testing.T) {
	st := openTestStore(t)
	for _, id := range []string{"a", "b", "c"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("P")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "b", "c"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	// Remove A (display index 0), then C (display index 1 of [B, C]).
	if err := st.RemoveTrackFromPlaylist(pl.ID, "a"); err != nil {
		t.Fatal(err)
	}
	if err := st.RemoveTrackFromPlaylist(pl.ID, "c"); err != nil {
		t.Fatal(err)
	}
	// Undo C at its original display index 1.
	if err := st.InsertTrackAt(pl.ID, "c", 1); err != nil {
		t.Fatal(err)
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 2 || tracks[0].ID != "b" || tracks[1].ID != "c" {
		t.Fatalf("tracks = %+v, want [b c]", tracks)
	}
	// Positions must be contiguous 0..n-1.
	rows, err := st.db.Query(
		`SELECT position FROM playlist_tracks WHERE playlist_id = ? ORDER BY position`, pl.ID,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var got []int
	for rows.Next() {
		var pos int
		if err := rows.Scan(&pos); err != nil {
			t.Fatal(err)
		}
		got = append(got, pos)
	}
	if len(got) != 2 || got[0] != 0 || got[1] != 1 {
		t.Fatalf("positions = %v, want [0 1]", got)
	}
}

func TestInsertTrackAtDisplayIndexWithCoarsePositions(t *testing.T) {
	st := openTestStore(t)
	for _, id := range []string{"a", "b", "c"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("P")
	if err != nil {
		t.Fatal(err)
	}
	// Seed sparse positions 0, 2, 5 (as left by historical removals).
	for _, pair := range []struct {
		id  string
		pos int
	}{{"a", 0}, {"b", 2}, {"c", 5}} {
		if _, err := st.db.Exec(
			`INSERT INTO playlist_tracks(playlist_id, track_id, position) VALUES (?, ?, ?)`,
			pl.ID, pair.id, pair.pos,
		); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.InsertTrackAt(pl.ID, "b", 2); err != nil {
		t.Fatal(err)
	}
	// b is already present: no-op.
	if err := st.RemoveTrackFromPlaylist(pl.ID, "c"); err != nil {
		t.Fatal(err)
	}
	// Undo c at display index 2 of [a, b] → append at end.
	if err := st.InsertTrackAt(pl.ID, "c", 2); err != nil {
		t.Fatal(err)
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 3 || tracks[0].ID != "a" || tracks[1].ID != "b" || tracks[2].ID != "c" {
		t.Fatalf("tracks = %+v, want [a b c]", tracks)
	}
}

func TestMoveAndInsertNormalizeCoarsePositions(t *testing.T) {
	st := openTestStore(t)
	for _, id := range []string{"a", "b", "c", "d"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Gaps")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "b", "c"} {
		if _, err := st.db.Exec(
			`INSERT INTO playlist_tracks(playlist_id, track_id, position) VALUES (?, ?, ?)`,
			pl.ID, id, i*5,
		); err != nil {
			t.Fatal(err)
		}
	}
	positions := func() []int {
		rows, err := st.db.Query(
			`SELECT position FROM playlist_tracks WHERE playlist_id = ? ORDER BY position`, pl.ID)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = rows.Close() }()
		var out []int
		for rows.Next() {
			var p int
			if err := rows.Scan(&p); err != nil {
				t.Fatal(err)
			}
			out = append(out, p)
		}
		return out
	}
	if err := st.MoveTrack(pl.ID, "a", 1); err != nil {
		t.Fatal(err)
	}
	if got := positions(); fmt.Sprint(got) != "[0 1 2]" {
		t.Fatalf("move positions = %v, want [0 1 2]", got)
	}
	if err := st.InsertTrackAt(pl.ID, "d", 1); err != nil {
		t.Fatal(err)
	}
	if got := positions(); fmt.Sprint(got) != "[0 1 2 3]" {
		t.Fatalf("insert positions = %v, want [0 1 2 3]", got)
	}
	order, err := st.orderedTrackIDsInTxForTest(pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(order) != "[b d a c]" {
		t.Fatalf("order = %v, want [b d a c]", order)
	}
}

func (s *Store) orderedTrackIDsInTxForTest(playlistID string) ([]string, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	ids, err := orderedTrackIDs(tx, playlistID)
	if err != nil {
		return nil, err
	}
	return ids, nil
}

func TestMoveTrackNormalizesPrefixGap(t *testing.T) {
	st := openTestStore(t)
	for _, id := range []string{"a", "b", "c"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Gaps")
	if err != nil {
		t.Fatal(err)
	}
	// Positions 0, 2, 5 with the gapped prefix before the moved pair.
	for _, pair := range []struct {
		id  string
		pos int
	}{{"a", 0}, {"b", 2}, {"c", 5}} {
		if _, err := st.db.Exec(
			`INSERT INTO playlist_tracks(playlist_id, track_id, position) VALUES (?, ?, ?)`,
			pl.ID, pair.id, pair.pos,
		); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.MoveTrack(pl.ID, "c", -1); err != nil {
		t.Fatal(err)
	}
	rows, err := st.db.Query(
		`SELECT track_id, position FROM playlist_tracks WHERE playlist_id = ? ORDER BY position`, pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var got []string
	for rows.Next() {
		var id string
		var pos int
		if err := rows.Scan(&id, &pos); err != nil {
			t.Fatal(err)
		}
		got = append(got, fmt.Sprintf("%s:%d", id, pos))
	}
	if fmt.Sprint(got) != "[a:0 c:1 b:2]" {
		t.Fatalf("rows = %v, want [a:0 c:1 b:2]", got)
	}
}

func TestInsertTrackAtKeepsPrefixPositions(t *testing.T) {
	st := openTestStore(t)
	for _, id := range []string{"a", "b", "c", "d"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("P")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "b", "c"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	// Appending must not touch rows before the end.
	if err := st.InsertTrackAt(pl.ID, "d", 3); err != nil {
		t.Fatal(err)
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 4 || tracks[0].ID != "a" || tracks[1].ID != "b" || tracks[2].ID != "c" || tracks[3].ID != "d" {
		t.Fatalf("tracks = %+v, want [a b c d]", tracks)
	}
}

func TestMoveTrackMultipleStepsAndBounds(t *testing.T) {
	st := openTestStore(t)
	for _, id := range []string{"a", "b", "c", "d", "e"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("P")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "b", "c", "d", "e"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	// Multi-swap semantics: MoveTrack exchanges the track with the row at
	// from+delta.  Move a to the end, then e back two places.
	if err := st.MoveTrack(pl.ID, "a", 4); err != nil {
		t.Fatal(err)
	}
	if err := st.MoveTrack(pl.ID, "e", -2); err != nil {
		t.Fatal(err)
	}
	ids, err := st.orderedTrackIDsInTxForTest(pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(ids) != "[e b c d a]" {
		t.Fatalf("ids = %v, want [e b c d a]", ids)
	}
	// Bounds: moving the first track up or the last track down is a no-op.
	if err := st.MoveTrack(pl.ID, "c", -1); err != nil {
		t.Fatal(err)
	}
	if err := st.MoveTrack(pl.ID, "a", 5); err != nil {
		t.Fatal(err)
	}
	rows, err := st.db.Query(
		`SELECT track_id, position FROM playlist_tracks WHERE playlist_id = ? ORDER BY position`, pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var got []string
	for rows.Next() {
		var id string
		var pos int
		if err := rows.Scan(&id, &pos); err != nil {
			t.Fatal(err)
		}
		got = append(got, fmt.Sprintf("%s:%d", id, pos))
	}
	if fmt.Sprint(got) != "[e:0 c:1 b:2 d:3 a:4]" {
		t.Fatalf("rows = %v, want [e:0 c:1 b:2 d:3 a:4]", got)
	}
}

func TestInsertTrackAtEmptyPlaylistAndClamp(t *testing.T) {
	st := openTestStore(t)
	for _, id := range []string{"a", "b"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Empty")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.InsertTrackAt(pl.ID, "a", 99); err != nil {
		t.Fatal(err)
	}
	if err := st.InsertTrackAt(pl.ID, "b", -3); err != nil {
		t.Fatal(err)
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 2 || tracks[0].ID != "b" || tracks[1].ID != "a" {
		t.Fatalf("tracks = %+v, want [b a]", tracks)
	}
}

func BenchmarkMoveTrack1000(b *testing.B) {
	st, pl := benchPlaylist1000(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		id := fmt.Sprintf("id-%d", i%1000)
		if err := st.MoveTrack(pl.ID, id, 1); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkInsertTrackAt1000(b *testing.B) {
	st, pl := benchPlaylist1000(b)
	all := make([]string, 1000)
	for i := range all {
		all[i] = fmt.Sprintf("id-%d", i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if err := st.RemoveTrackFromPlaylist(pl.ID, "id-0"); err != nil {
			b.Fatal(err)
		}
		if err := st.InsertTrackAt(pl.ID, "id-0", 0); err != nil {
			b.Fatal(err)
		}
	}
}

func benchPlaylist1000(b *testing.B) (*Store, Playlist) {
	b.Helper()
	st, err := Open(filepath.Join(b.TempDir(), "bench.db"))
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { _ = st.Close() })
	pl, err := st.CreatePlaylist("Bench")
	if err != nil {
		b.Fatal(err)
	}
	for i := range 1000 {
		id := fmt.Sprintf("id-%d", i)
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: id}, 1); err != nil {
			b.Fatal(err)
		}
		if err := st.AddTrackToPlaylist(pl.ID, id, i); err != nil {
			b.Fatal(err)
		}
	}
	return st, pl
}

func playlistNames(t *testing.T, st *Store) []string {
	t.Helper()
	pls, err := st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, len(pls))
	for i, p := range pls {
		names[i] = p.Name
	}
	return names
}

func TestPlaylistMigrationLegacyOrderPreserved(t *testing.T) {
	st := openTestStore(t)
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	// Simulate a pre-migration-7 database: drop the position column and
	// re-record migration 7 as pending.
	if _, err := st.db.Exec(`ALTER TABLE playlists DROP COLUMN position`); err != nil {
		t.Fatalf("drop position: %v", err)
	}
	if _, err := st.db.Exec(`DELETE FROM schema_migrations WHERE version = 7`); err != nil {
		t.Fatal(err)
	}
	for i, name := range []string{"Alpha", "Bravo", "Charlie"} {
		if _, err := st.db.Exec(
			`INSERT INTO playlists(id, name, created_at) VALUES (?, ?, ?)`,
			fmt.Sprintf("legacy-%d", i), name, 1700000000+i,
		); err != nil {
			t.Fatal(err)
		}
	}
	if err := migrate(st.db); err != nil {
		t.Fatalf("re-run migrations: %v", err)
	}
	want := []string{"Favorites", "Alpha", "Bravo", "Charlie"}
	got := playlistNames(t, st)
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("legacy order = %v, want %v", got, want)
	}
}

func TestMovePlaylistSwapBoundsAndFavorites(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "move.db")
	st, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	a, _ := st.CreatePlaylist("Alpha")
	_, _ = st.CreatePlaylist("Bravo")
	c, _ := st.CreatePlaylist("Charlie")

	// Favorites never moves.
	if err := st.MovePlaylist(FavoritesPlaylistID, 1); err != nil {
		t.Fatal(err)
	}
	if got := playlistNames(t, st); fmt.Sprint(got) != "[Favorites Alpha Bravo Charlie]" {
		t.Fatalf("after favorites move = %v", got)
	}
	// First up / last down are no-ops.
	if err := st.MovePlaylist(a.ID, -1); err != nil {
		t.Fatal(err)
	}
	if err := st.MovePlaylist(c.ID, 1); err != nil {
		t.Fatal(err)
	}
	if got := playlistNames(t, st); fmt.Sprint(got) != "[Favorites Alpha Bravo Charlie]" {
		t.Fatalf("after boundary moves = %v", got)
	}
	// Move Alpha down twice: Alpha ends up last, order follows each step.
	if err := st.MovePlaylist(a.ID, 1); err != nil {
		t.Fatal(err)
	}
	if got := playlistNames(t, st); fmt.Sprint(got) != "[Favorites Bravo Alpha Charlie]" {
		t.Fatalf("after down = %v", got)
	}
	if err := st.MovePlaylist(a.ID, 1); err != nil {
		t.Fatal(err)
	}
	if got := playlistNames(t, st); fmt.Sprint(got) != "[Favorites Bravo Charlie Alpha]" {
		t.Fatalf("after second down = %v", got)
	}
	// Move Charlie up twice.
	if err := st.MovePlaylist(c.ID, -1); err != nil {
		t.Fatal(err)
	}
	if got := playlistNames(t, st); fmt.Sprint(got) != "[Favorites Charlie Bravo Alpha]" {
		t.Fatalf("after up = %v", got)
	}
	// Positions among non-favorites are contiguous 0..n-1.
	rows, err := st.db.Query(`SELECT position FROM playlists WHERE id != ? ORDER BY position`, FavoritesPlaylistID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var pos []int
	for rows.Next() {
		var p int
		if err := rows.Scan(&p); err != nil {
			t.Fatal(err)
		}
		pos = append(pos, p)
	}
	if fmt.Sprint(pos) != "[0 1 2]" {
		t.Fatalf("positions = %v, want [0 1 2]", pos)
	}
	// Unknown ID is a no-op.
	if err := st.MovePlaylist("missing", 1); err != nil {
		t.Fatal(err)
	}
	if got := playlistNames(t, st); fmt.Sprint(got) != "[Favorites Charlie Bravo Alpha]" {
		t.Fatalf("after unknown move = %v", got)
	}
	// New playlists append after the custom order.
	d, _ := st.CreatePlaylist("Delta")
	if got := playlistNames(t, st); fmt.Sprint(got) != "[Favorites Charlie Bravo Alpha Delta]" {
		t.Fatalf("after create = %v", got)
	}
	_ = d
	_ = st.Close()

	st2, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st2.Close() }()
	if got := playlistNames(t, st2); fmt.Sprint(got) != "[Favorites Charlie Bravo Alpha Delta]" {
		t.Fatalf("reloaded order = %v", got)
	}
}

func TestDuplicatePlaylistCopiesValidTracksInOrder(t *testing.T) {
	st := openTestStore(t)
	for _, id := range []string{"a", "b", "c", "d"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	src, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"c", "a", "d"} {
		if err := st.AddTrackToPlaylist(src.ID, id, 0); err != nil {
			t.Fatal(err)
		}
	}
	// Remove the middle track so the source order is c, a, d and then delete
	// "c" from the library to verify missing tracks are not copied.
	if err := st.RemoveTrackFromPlaylist(src.ID, "a"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.db.Exec(`DELETE FROM tracks WHERE id = 'c'`); err != nil {
		t.Fatal(err)
	}

	cp, err := st.DuplicatePlaylist(src.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cp.Name != "Road (copy)" {
		t.Fatalf("copy name = %q, want %q", cp.Name, "Road (copy)")
	}
	if cp.ID == src.ID || cp.ID == "" {
		t.Fatalf("copy id = %q, must differ from source %q", cp.ID, src.ID)
	}
	tracks, err := st.GetPlaylistTracks(cp.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 1 || tracks[0].ID != "d" {
		t.Fatalf("copied tracks = %+v, want only d", tracks)
	}
	if count, _ := st.PlaylistTrackCount(cp.ID); count != 1 {
		t.Fatalf("copy count = %d, want 1", count)
	}
	// Source is untouched.
	srcTracks, _ := st.GetPlaylistTracks(src.ID)
	if len(srcTracks) != 1 || srcTracks[0].ID != "d" {
		t.Fatalf("source tracks changed: %+v", srcTracks)
	}
	// Copied positions are contiguous starting at 0.
	var pos []int
	rows, err := st.db.Query(`SELECT position FROM playlist_tracks WHERE playlist_id = ? ORDER BY position`, cp.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var p int
		if err := rows.Scan(&p); err != nil {
			t.Fatal(err)
		}
		pos = append(pos, p)
	}
	if fmt.Sprint(pos) != "[0]" {
		t.Fatalf("copy positions = %v, want [0]", pos)
	}
}

func TestDuplicatePlaylistNameSuffixes(t *testing.T) {
	st := openTestStore(t)
	src, err := st.CreatePlaylist("Mix")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Mix (copy)", "Mix (copy 2)", "Mix (copy 3)"}
	for i, name := range want {
		cp, err := st.DuplicatePlaylist(src.ID)
		if err != nil {
			t.Fatalf("dup %d: %v", i, err)
		}
		if cp.Name != name {
			t.Fatalf("dup %d name = %q, want %q", i, cp.Name, name)
		}
	}
}

func TestDuplicatePlaylistErrorsAndFavorites(t *testing.T) {
	st := openTestStore(t)
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	if _, err := st.DuplicatePlaylist("missing"); err == nil {
		t.Fatal("duplicating a missing playlist should error")
	}
	// Copying Favorites yields an ordinary playlist with its tracks.
	if err := st.UpsertTrack(library.Track{ID: "f1", Path: "/music/f1.mp3", Title: "Fav"}, 1); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(FavoritesPlaylistID, "f1", 0); err != nil {
		t.Fatal(err)
	}
	cp, err := st.DuplicatePlaylist(FavoritesPlaylistID)
	if err != nil {
		t.Fatal(err)
	}
	if cp.ID == FavoritesPlaylistID {
		t.Fatal("copy reused the Favorites ID")
	}
	tracks, _ := st.GetPlaylistTracks(cp.ID)
	if len(tracks) != 1 || tracks[0].ID != "f1" {
		t.Fatalf("favorites copy tracks = %+v", tracks)
	}
}

func TestImportPlaylistMatchesPathsInOrder(t *testing.T) {
	st := openTestStore(t)
	for _, id := range []string{"a", "b", "c"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	pl, count, err := st.ImportPlaylist("Mix", []string{"/music/c.mp3", "/nope.mp3", "/music/a.mp3", "/music/c.mp3"})
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("count = %d, want 2", count)
	}
	if pl.Name != "Mix" {
		t.Fatalf("name = %q", pl.Name)
	}
	tracks, _ := st.GetPlaylistTracks(pl.ID)
	var ids []string
	for _, tr := range tracks {
		ids = append(ids, tr.ID)
	}
	if strings.Join(ids, ",") != "c,a" {
		t.Fatalf("imported ids = %v, want [c a]", ids)
	}
	// Second import with the same name gets a numeric suffix.
	pl2, _, err := st.ImportPlaylist("Mix", []string{"/music/b.mp3"})
	if err != nil {
		t.Fatal(err)
	}
	if pl2.Name != "Mix (2)" {
		t.Fatalf("second name = %q, want Mix (2)", pl2.Name)
	}
	// Zero matches still creates an empty playlist.
	pl3, count3, err := st.ImportPlaylist("Empty Mix", []string{"/missing.mp3"})
	if err != nil || count3 != 0 || pl3.TrackCount != 0 {
		t.Fatalf("empty import = %+v count=%d err=%v", pl3, count3, err)
	}
	if _, _, err := st.ImportPlaylist("   ", []string{"/music/a.mp3"}); err == nil {
		t.Fatal("blank name should error")
	}
}

func TestCreatePlaylistFromTrackIDsSkipsMissingAndDedups(t *testing.T) {
	st := openTestStore(t)
	for _, id := range []string{"a", "b", "c"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	pl, count, err := st.CreatePlaylistFromTrackIDs("Queue", []string{"c", "", "missing", "a", "c", "b"})
	if err != nil {
		t.Fatal(err)
	}
	if count != 3 || pl.Name != "Queue" || pl.TrackCount != 3 {
		t.Fatalf("result = %+v count=%d", pl, count)
	}
	tracks, _ := st.GetPlaylistTracks(pl.ID)
	var ids []string
	for _, tr := range tracks {
		ids = append(ids, tr.ID)
	}
	if strings.Join(ids, ",") != "c,a,b" {
		t.Fatalf("tracks = %v, want [c a b]", ids)
	}
	// Numeric suffix on conflict.
	pl2, _, err := st.CreatePlaylistFromTrackIDs("Queue", []string{"a"})
	if err != nil || pl2.Name != "Queue (2)" {
		t.Fatalf("second = %+v err=%v", pl2, err)
	}
	pl3, _, err := st.CreatePlaylistFromTrackIDs("Queue", []string{"a"})
	if err != nil || pl3.Name != "Queue (3)" {
		t.Fatalf("third = %+v err=%v", pl3, err)
	}
	// Empty name errors; empty IDs still creates an empty playlist.
	if _, _, err := st.CreatePlaylistFromTrackIDs("  ", []string{"a"}); err == nil {
		t.Fatal("blank name should error")
	}
	empty, count, err := st.CreatePlaylistFromTrackIDs("Empty", nil)
	if err != nil || count != 0 || empty.TrackCount != 0 {
		t.Fatalf("empty = %+v count=%d err=%v", empty, count, err)
	}
}

func TestShufflePlaylistPermutationAndContiguous(t *testing.T) {
	st := openTestStore(t)
	var want []string
	for _, id := range []string{"a", "b", "c", "d", "e", "f"} {
		want = append(want, id)
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Shuffle")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range want {
		if err := st.AddTrackToPlaylist(pl.ID, id, 0); err != nil {
			t.Fatal(err)
		}
	}
	// Deterministic "random" source: reverse the order via Fisher-Yates.
	calls := 0
	seq := []int{0, 1, 2, 3, 4}
	err = st.ShufflePlaylistWithRand(pl.ID, func(n int) int {
		if calls >= len(seq) {
			return 0
		}
		v := seq[calls]
		calls++
		if v >= n {
			v = n - 1
		}
		return v
	})
	if err != nil {
		t.Fatal(err)
	}
	tracks, _ := st.GetPlaylistTracks(pl.ID)
	if len(tracks) != len(want) {
		t.Fatalf("shuffled count = %d, want %d", len(tracks), len(want))
	}
	gotSet := map[string]bool{}
	for _, tr := range tracks {
		gotSet[tr.ID] = true
	}
	for _, id := range want {
		if !gotSet[id] {
			t.Fatalf("shuffle lost track %q", id)
		}
	}
	// Positions are contiguous 0..n-1.
	rows, err := st.db.Query(`SELECT position FROM playlist_tracks WHERE playlist_id = ? ORDER BY position`, pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var pos []int
	for rows.Next() {
		var p int
		_ = rows.Scan(&p)
		pos = append(pos, p)
	}
	if fmt.Sprint(pos) != "[0 1 2 3 4 5]" {
		t.Fatalf("positions = %v, want 0..5", pos)
	}
	// Survives reload.
	pls, _ := st.GetPlaylists()
	_ = pls
	tracks2, _ := st.GetPlaylistTracks(pl.ID)
	if len(tracks2) != len(want) {
		t.Fatalf("reloaded count = %d", len(tracks2))
	}
}

func TestShufflePlaylistNoops(t *testing.T) {
	st := openTestStore(t)
	// Unknown playlist.
	if err := st.ShufflePlaylist("nope"); err != nil {
		t.Fatalf("unknown shuffle err = %v", err)
	}
	empty, _ := st.CreatePlaylist("Empty")
	if err := st.ShufflePlaylist(empty.ID); err != nil {
		t.Fatalf("empty shuffle err = %v", err)
	}
	if err := st.UpsertTrack(library.Track{ID: "a", Path: "/music/a.mp3", Title: "a"}, 1); err != nil {
		t.Fatal(err)
	}
	one, _ := st.CreatePlaylist("One")
	_ = st.AddTrackToPlaylist(one.ID, "a", 0)
	if err := st.ShufflePlaylist(one.ID); err != nil {
		t.Fatalf("single shuffle err = %v", err)
	}
	tr, _ := st.GetPlaylistTracks(one.ID)
	if len(tr) != 1 || tr[0].ID != "a" {
		t.Fatalf("single shuffle changed playlist: %+v", tr)
	}
}

func TestReorderPlaylistPersistsAndValidates(t *testing.T) {
	st := openTestStore(t)
	for _, id := range []string{"a", "b", "c"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Ordered")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"a", "b", "c"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, 0); err != nil {
			t.Fatal(err)
		}
	}

	// Reorder to c, a, b.
	if err := st.ReorderPlaylist(pl.ID, []string{"c", "a", "b"}); err != nil {
		t.Fatalf("ReorderPlaylist: %v", err)
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 3 || tracks[0].ID != "c" || tracks[1].ID != "a" || tracks[2].ID != "b" {
		t.Fatalf("tracks after reorder = %v", tracks)
	}
	// Positions must be contiguous 0..n-1.
	rows, err := st.db.Query(`SELECT position FROM playlist_tracks WHERE playlist_id = ? ORDER BY position`, pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var positions []int
	for rows.Next() {
		var p int
		if err := rows.Scan(&p); err != nil {
			t.Fatal(err)
		}
		positions = append(positions, p)
	}
	if fmt.Sprint(positions) != "[0 1 2]" {
		t.Fatalf("positions = %v, want [0 1 2]", positions)
	}

	// Unknown, duplicate, missing and extra IDs are rejected without changes.
	badCases := [][]string{
		{"c", "a"},               // missing
		{"c", "a", "b", "d"},     // unknown
		{"c", "c", "a"},          // duplicate
		{"c", "a", "a"},          // duplicate replacing b
		{"c", "a", "missing-id"}, // unknown
	}
	for _, ids := range badCases {
		if err := st.ReorderPlaylist(pl.ID, ids); err == nil {
			t.Errorf("ReorderPlaylist(%v) succeeded, want error", ids)
		}
	}
	tracks, _ = st.GetPlaylistTracks(pl.ID)
	if len(tracks) != 3 || tracks[0].ID != "c" || tracks[1].ID != "a" || tracks[2].ID != "b" {
		t.Fatalf("failed reorders changed playlist: %v", tracks)
	}

	// Empty playlist accepts an empty order as a no-op and rejects non-empty.
	empty, err := st.CreatePlaylist("Empty")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.ReorderPlaylist(empty.ID, nil); err != nil {
		t.Fatalf("empty reorder: %v", err)
	}
	if err := st.ReorderPlaylist(empty.ID, []string{"a"}); err == nil {
		t.Fatal("empty playlist accepted a track")
	}
}

func TestDeletePlaylistSnapshotAndRestoreRoundTrip(t *testing.T) {
	st := openTestStore(t)
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertTrack(library.Track{ID: "a", Path: "/m/a.mp3", Title: "A"}, 1); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertTrack(library.Track{ID: "b", Path: "/m/b.mp3", Title: "B"}, 1); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertTrack(library.Track{ID: "c", Path: "/m/c.mp3", Title: "C"}, 1); err != nil {
		t.Fatal(err)
	}
	first, err := st.CreatePlaylist("First")
	if err != nil {
		t.Fatal(err)
	}
	target, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	last, err := st.CreatePlaylist("Last")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"c", "a", "b"} {
		if err := st.AddTrackToPlaylist(target.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}

	snap, err := st.DeletePlaylistSnapshot(target.ID)
	if err != nil {
		t.Fatal(err)
	}
	if snap.ID != target.ID || snap.Name != "Road" || snap.Position != 1 {
		t.Fatalf("snapshot = %+v", snap)
	}
	if got := strings.Join(snap.TrackIDs, ","); got != "c,a,b" {
		t.Fatalf("snapshot tracks = %s, want c,a,b", got)
	}
	if _, err := st.RestorePlaylist(snap); err != nil {
		t.Fatalf("restore failed: %v", err)
	}
	if _, err := st.RestorePlaylist(snap); err == nil {
		t.Fatal("restoring an existing ID should fail")
	}
	pls, err := st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	wantOrder := []string{FavoritesPlaylistID, first.ID, target.ID, last.ID}
	if len(pls) != len(wantOrder) {
		t.Fatalf("playlists = %+v", pls)
	}
	for i, id := range wantOrder {
		if pls[i].ID != id {
			t.Fatalf("order[%d] = %s, want %s (%+v)", i, pls[i].ID, id, pls)
		}
	}
	tracks, err := st.GetPlaylistTracks(target.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 3 || tracks[0].ID != "c" || tracks[1].ID != "a" || tracks[2].ID != "b" {
		t.Fatalf("restored tracks = %+v", tracks)
	}
	if pls[2].TrackCount != 3 {
		t.Fatalf("restored count = %d, want 3", pls[2].TrackCount)
	}
}

func TestRestorePlaylistEdgeCases(t *testing.T) {
	st := openTestStore(t)
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	if snap, err := st.DeletePlaylistSnapshot(FavoritesPlaylistID); err != nil || snap.ID != "" {
		t.Fatalf("favorites snapshot = %+v, %v", snap, err)
	}
	if snap, err := st.DeletePlaylistSnapshot("nope"); err != nil || snap.ID != "" {
		t.Fatalf("unknown snapshot = %+v, %v", snap, err)
	}
	if _, err := st.RestorePlaylist(PlaylistSnapshot{}); err == nil {
		t.Fatal("empty snapshot should fail")
	}
	pl, err := st.CreatePlaylist("Tail")
	if err != nil {
		t.Fatal(err)
	}
	snap, err := st.DeletePlaylistSnapshot(pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	snap.Position = 99
	restored, err := st.RestorePlaylist(snap)
	if err != nil {
		t.Fatal(err)
	}
	if restored.TrackCount != 0 {
		t.Fatalf("track count = %d, want 0", restored.TrackCount)
	}
	pls, err := st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	if len(pls) != 2 || pls[1].ID != pl.ID {
		t.Fatalf("clamped restore order = %+v", pls)
	}
}

func TestGetPlaylistsIncludesTotalDuration(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "dur.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	for i, tr := range []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "A", Duration: 90 * time.Second},
		{ID: "b", Path: "/m/b.mp3", Title: "B", Duration: 300 * time.Second},
		{ID: "c", Path: "/m/c.mp3", Title: "C", Duration: 60 * time.Second},
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	empty, err := st.CreatePlaylist("Empty")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "b", "missing"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.AddTrackToPlaylist(FavoritesPlaylistID, "c", 0); err != nil {
		t.Fatal(err)
	}
	pls, err := st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]Playlist{}
	for _, p := range pls {
		byID[p.ID] = p
	}
	if got := byID[pl.ID].TotalDuration; got != 390*time.Second {
		t.Fatalf("Road total duration = %v, want 390s", got)
	}
	if got := byID[empty.ID].TotalDuration; got != 0 {
		t.Fatalf("Empty total duration = %v, want 0", got)
	}
	if got := byID[FavoritesPlaylistID].TotalDuration; got != 60*time.Second {
		t.Fatalf("Favorites total duration = %v, want 60s", got)
	}
	// Deleting the linked track removes its duration from the aggregate.
	if _, err := st.PruneMissing(map[string]struct{}{"/m/b.mp3": {}, "/m/c.mp3": {}}); err != nil {
		t.Fatal(err)
	}
	pls, err = st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range pls {
		if p.ID == pl.ID && p.TotalDuration != 300*time.Second {
			t.Fatalf("Road total after prune = %v, want 300s", p.TotalDuration)
		}
	}
}

func TestRewritePlaylistTracks(t *testing.T) {
	st := openTestStore(t)
	for _, id := range []string{"a", "b", "c"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/m/" + id + ".mp3", Title: id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Mix")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "b", "c"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.RewritePlaylistTracks(pl.ID, []string{"c", "a"}); err != nil {
		t.Fatalf("RewritePlaylistTracks: %v", err)
	}
	got, _ := st.GetPlaylistTracks(pl.ID)
	if len(got) != 2 || got[0].ID != "c" || got[1].ID != "a" {
		t.Fatalf("rewritten tracks = %v", got)
	}
	if err := st.RewritePlaylistTracks(pl.ID, []string{"a", "a"}); err == nil {
		t.Fatal("duplicate id accepted")
	}
	if err := st.RewritePlaylistTracks(pl.ID, []string{"b"}); err == nil {
		t.Fatal("removed track accepted")
	}
	if err := st.RewritePlaylistTracks(pl.ID, []string{"nope"}); err == nil {
		t.Fatal("unknown track accepted")
	}
	// Failed rewrites leave the playlist untouched.
	if got, _ := st.GetPlaylistTracks(pl.ID); len(got) != 2 {
		t.Fatalf("failed rewrite changed playlist: %v", got)
	}
}

func TestCreateUniquePlaylist(t *testing.T) {
	st := openTestStore(t)
	pl, err := st.CreateUniquePlaylist("Mix")
	if err != nil || pl.Name != "Mix" {
		t.Fatalf("first = (%+v, %v)", pl, err)
	}
	pl2, err := st.CreateUniquePlaylist("Mix")
	if err != nil || pl2.Name != "Mix (2)" {
		t.Fatalf("second = (%+v, %v)", pl2, err)
	}
	if pl2.ID == pl.ID {
		t.Fatal("duplicate playlist ID")
	}
	if _, err := st.CreateUniquePlaylist("   "); err == nil {
		t.Fatal("blank name accepted")
	}
	if _, err := st.CreateUniquePlaylist("Favorites"); err == nil {
		t.Fatal("reserved favorites name accepted")
	}
}

func TestStoreGetPlaylistByNameCaseSensitive(t *testing.T) {
	st := openTestStore(t)
	if _, err := st.CreatePlaylist("Road Trip"); err != nil {
		t.Fatal(err)
	}
	pl, err := st.GetPlaylistByName("Road Trip")
	if err != nil {
		t.Fatalf("GetPlaylistByName: %v", err)
	}
	if pl.Name != "Road Trip" {
		t.Fatalf("name = %q", pl.Name)
	}
	if _, err := st.GetPlaylistByName("road trip"); err == nil {
		t.Fatal("case-mismatched lookup succeeded, want error")
	}
	if _, err := st.GetPlaylistByName("Missing"); err == nil {
		t.Fatal("missing lookup succeeded, want error")
	}
}

func TestDuplicatePlaylistNamedExplicitName(t *testing.T) {
	st := openTestStore(t)
	if err := st.UpsertTrack(library.Track{ID: "t1", Path: "/music/t1.mp3", Title: "One"}, 1); err != nil {
		t.Fatal(err)
	}
	src, err := st.CreatePlaylist("Mix")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(src.ID, "t1", 0); err != nil {
		t.Fatal(err)
	}
	// Explicit copy name (trimmed) is used as-is on the first copy.
	cp1, err := st.DuplicatePlaylistNamed(src.ID, "  Road Trip  ")
	if err != nil {
		t.Fatal(err)
	}
	if cp1.Name != "Road Trip" {
		t.Fatalf("copy1 name = %q, want Road Trip", cp1.Name)
	}
	tracks, err := st.GetPlaylistTracks(cp1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 1 || tracks[0].ID != "t1" {
		t.Fatalf("copy1 tracks = %+v, want t1", tracks)
	}
	// The same name again gets a plain numeric suffix "(2)", then "(3)",
	// while explicit names never collide with the implicit "(copy)" suffix.
	cp2, err := st.DuplicatePlaylistNamed(src.ID, "Road Trip")
	if err != nil {
		t.Fatal(err)
	}
	if cp2.Name != "Road Trip (2)" {
		t.Fatalf("copy2 name = %q, want Road Trip (2)", cp2.Name)
	}
	cp3, err := st.DuplicatePlaylistNamed(src.ID, "Road Trip")
	if err != nil {
		t.Fatal(err)
	}
	if cp3.Name != "Road Trip (3)" {
		t.Fatalf("copy3 name = %q, want Road Trip (3)", cp3.Name)
	}
	// Blank explicit name falls back to the default "(copy)" naming.
	cp4, err := st.DuplicatePlaylistNamed(src.ID, "   ")
	if err != nil {
		t.Fatal(err)
	}
	if cp4.Name != "Mix (copy)" {
		t.Fatalf("blank copy name = %q, want Mix (copy)", cp4.Name)
	}
	// Missing source ID reports an error.
	if _, err := st.DuplicatePlaylistNamed("missing", "Any"); err == nil {
		t.Fatal("duplicating a missing playlist should error")
	}
}

func TestUniquePlaylistNameAndCopyName(t *testing.T) {
	st := openTestStore(t)
	// UniquePlaylistName returns base when free and numeric suffixes after.
	got, err := st.UniquePlaylistName("Road")
	if err != nil || got != "Road" {
		t.Fatalf("free name = %q err=%v, want Road", got, err)
	}
	for _, name := range []string{"Road", "Road (2)"} {
		if _, err := st.CreatePlaylist(name); err != nil {
			t.Fatal(err)
		}
	}
	got, err = st.UniquePlaylistName("Road")
	if err != nil || got != "Road (3)" {
		t.Fatalf("taken name = %q err=%v, want Road (3)", got, err)
	}
	// CopyNameFor walks the "(copy)" family without needing the row.
	cpn, err := st.CopyNameFor("favorites", "")
	if err != nil || cpn != "favorites (copy)" {
		t.Fatalf("CopyNameFor = %q err=%v, want favorites (copy)", cpn, err)
	}
	if _, err := st.CreatePlaylist("favorites (copy)"); err != nil {
		t.Fatal(err)
	}
	cpn, _ = st.CopyNameFor("favorites", "")
	if cpn != "favorites (copy 2)" {
		t.Fatalf("CopyNameFor after collision = %q, want favorites (copy 2)", cpn)
	}
	cpn, _ = st.CopyNameFor("favorites", "  Fresh Copy ")
	if cpn != "Fresh Copy" {
		t.Fatalf("CopyNameFor explicit = %q, want Fresh Copy", cpn)
	}
	if _, err := st.CreatePlaylist("Fresh Copy"); err != nil {
		t.Fatal(err)
	}
	cpn, _ = st.CopyNameFor("favorites", "Fresh Copy")
	if cpn != "Fresh Copy (2)" {
		t.Fatalf("CopyNameFor explicit collision = %q, want Fresh Copy (2)", cpn)
	}
	// UniqueCopyName: explicit name suffixes and missing id errors.
	got, err = st.UniqueCopyName("missing", "")
	if err == nil || got != "" {
		t.Fatalf("missing id UniqueCopyName = (%q, %v), want error", got, err)
	}
	road, err := st.GetPlaylistByName("Road")
	if err != nil {
		t.Fatal(err)
	}
	got, err = st.UniqueCopyName(road.ID, "Backup")
	if err != nil || got != "Backup" {
		t.Fatalf("explicit name = %q err=%v, want Backup", got, err)
	}
	if _, err := st.CreatePlaylist("Backup"); err != nil {
		t.Fatal(err)
	}
	got, _ = st.UniqueCopyName(road.ID, " Backup ")
	if got != "Backup (2)" {
		t.Fatalf("explicit collision = %q, want Backup (2)", got)
	}
	got, _ = st.UniqueCopyName(road.ID, "")
	if got != "Road (copy)" {
		t.Fatalf("default copy name = %q, want Road (copy)", got)
	}
}

func TestRenamePlaylistRejectsDuplicatesAndReserved(t *testing.T) {
	st := openTestStore(t)
	if _, err := st.CreatePlaylist("Road"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreatePlaylist("Highway"); err != nil {
		t.Fatal(err)
	}
	road, err := st.GetPlaylistByName("Road")
	if err != nil {
		t.Fatal(err)
	}
	// Conflict: renaming Road to Highway fails and changes nothing.
	if err := st.RenamePlaylist(road.ID, "Highway"); err == nil {
		t.Fatal("duplicate rename accepted")
	}
	if _, err := st.GetPlaylistByName("Road"); err != nil {
		t.Fatalf("Road lost after rejected rename: %v", err)
	}
	if _, err := st.GetPlaylistByName("Highway"); err != nil {
		t.Fatalf("Highway changed after rejected rename: %v", err)
	}
	// Reserved names (any case) and blank names are rejected.
	for _, bad := range []string{"favorites", "FAVORITES", "  Favorites ", "", "   "} {
		if err := st.RenamePlaylist(road.ID, bad); err == nil {
			t.Fatalf("rename to %q accepted", bad)
		}
	}
	if _, err := st.GetPlaylistByName("Road"); err != nil {
		t.Fatalf("Road lost after rejected reserved rename: %v", err)
	}
	// Favorites itself cannot be renamed.
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	if err := st.RenamePlaylist(FavoritesPlaylistID, "Mine"); err == nil {
		t.Fatal("favorites renamed")
	}
	// Renaming to the same name (with whitespace) is a no-op success.
	if err := st.RenamePlaylist(road.ID, "  Road  "); err != nil {
		t.Fatalf("self rename failed: %v", err)
	}
	// Case-only change is allowed (exact-match uniqueness).
	if err := st.RenamePlaylist(road.ID, "ROAD"); err != nil {
		t.Fatalf("case rename failed: %v", err)
	}
	if _, err := st.GetPlaylistByName("ROAD"); err != nil {
		t.Fatalf("ROAD missing: %v", err)
	}
	// Unknown ID still errors.
	if err := st.RenamePlaylist("missing", "X"); err == nil {
		t.Fatal("missing id accepted")
	}
}

func TestCreatePlaylistRejectsBlankAndReservedFallback(t *testing.T) {
	st := openTestStore(t)
	if _, err := st.CreatePlaylist("   "); err == nil {
		t.Fatal("blank playlist name accepted")
	}
	// CreatePlaylist trims surrounding whitespace.
	pl, err := st.CreatePlaylist("  Trimmed  ")
	if err != nil || pl.Name != "Trimmed" {
		t.Fatalf("trimmed create = (%+v, %v)", pl, err)
	}
	// Import naming the reserved Favorites list falls into the " (2)" family.
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		want string
	}{
		{"favorites", "favorites (2)"},
		{"FAVORITES", "FAVORITES (2)"},
	} {
		got, _, err := st.ImportPlaylist(tc.name, nil)
		if err != nil || got.Name != tc.want {
			t.Fatalf("ImportPlaylist(%q) = (%+v, %v), want %q", tc.name, got, err, tc.want)
		}
	}
	// A third reserved-name import collides with the existing "(2)".
	got, _, err := st.ImportPlaylist("favorites", nil)
	if err != nil || got.Name != "favorites (3)" {
		t.Fatalf("third reserved import = (%+v, %v)", got, err)
	}
	// CreatePlaylistFromTrackIDs applies the same reserved-name fallback.
	if err := st.UpsertTrack(library.Track{ID: "t1", Path: "/m/t1.mp3", Title: "T"}, 1); err != nil {
		t.Fatal(err)
	}
	got, n, err := st.CreatePlaylistFromTrackIDs("favorites", []string{"t1"})
	if err != nil || n != 1 || got.Name != "favorites (4)" {
		t.Fatalf("CreatePlaylistFromTrackIDs reserved = (%+v, %d, %v)", got, n, err)
	}
	// The built-in Favorites row and its name stay untouched.
	var favCount int
	if err := st.db.QueryRow(`SELECT COUNT(*) FROM playlists WHERE id = ?`, FavoritesPlaylistID).Scan(&favCount); err != nil || favCount != 1 {
		t.Fatalf("Favorites row count = (%d, %v)", favCount, err)
	}
}

func TestMovePlaylistToPosition(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "movepos.db")
	st, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	a, _ := st.CreatePlaylist("Alpha")
	_, _ = st.CreatePlaylist("Bravo")
	c, _ := st.CreatePlaylist("Charlie")
	_, _ = st.CreatePlaylist("Delta")

	// Move Charlie to the front.
	if err := st.MovePlaylistToPosition(c.ID, 0); err != nil {
		t.Fatal(err)
	}
	if got := playlistNames(t, st); fmt.Sprint(got) != "[Favorites Charlie Alpha Bravo Delta]" {
		t.Fatalf("after front move = %v", got)
	}
	// Clamp out-of-range targets to the end.
	if err := st.MovePlaylistToPosition(a.ID, 99); err != nil {
		t.Fatal(err)
	}
	if got := playlistNames(t, st); fmt.Sprint(got) != "[Favorites Charlie Bravo Delta Alpha]" {
		t.Fatalf("after clamped end move = %v", got)
	}
	// Negative target clamps to the front.
	if err := st.MovePlaylistToPosition(a.ID, -5); err != nil {
		t.Fatal(err)
	}
	if got := playlistNames(t, st); fmt.Sprint(got) != "[Favorites Alpha Charlie Bravo Delta]" {
		t.Fatalf("after clamped front move = %v", got)
	}
	// Same-position, unknown and Favorites moves are no-ops.
	for _, tc := range []struct {
		id string
		to int
	}{
		{c.ID, 1}, {"missing", 0}, {FavoritesPlaylistID, 0}, {"", 0},
	} {
		if err := st.MovePlaylistToPosition(tc.id, tc.to); err != nil {
			t.Fatalf("no-op %+v: %v", tc, err)
		}
	}
	if got := playlistNames(t, st); fmt.Sprint(got) != "[Favorites Alpha Charlie Bravo Delta]" {
		t.Fatalf("after no-ops = %v", got)
	}
}

func TestMoveTrackToPosition(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "movetrack.db")
	st, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{"a", "b", "c", "d"}
	tracks := []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "Alpha"},
		{ID: "b", Path: "/m/b.mp3", Title: "Beta"},
		{ID: "c", Path: "/m/c.mp3", Title: "Gamma"},
		{ID: "d", Path: "/m/d.mp3", Title: "Delta"},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range ids {
		if err := st.AddTrackToPlaylist(pl.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	trackIDs := func() string {
		got, err := st.GetPlaylistTracks(pl.ID)
		if err != nil {
			t.Fatal(err)
		}
		out := ""
		for i := range got {
			if i > 0 {
				out += ","
			}
			out += got[i].ID
		}
		return out
	}
	// Move d to the front.
	if err := st.MoveTrackToPosition(pl.ID, "d", 0); err != nil {
		t.Fatal(err)
	}
	if got := trackIDs(); got != "d,a,b,c" {
		t.Fatalf("after front move = %s", got)
	}
	// Clamp to the end.
	if err := st.MoveTrackToPosition(pl.ID, "d", 99); err != nil {
		t.Fatal(err)
	}
	if got := trackIDs(); got != "a,b,c,d" {
		t.Fatalf("after clamped end move = %s", got)
	}
	// Negative clamps to the front.
	if err := st.MoveTrackToPosition(pl.ID, "c", -3); err != nil {
		t.Fatal(err)
	}
	if got := trackIDs(); got != "c,a,b,d" {
		t.Fatalf("after clamped front move = %s", got)
	}
	// Same position, unknown track, unknown playlist are no-ops.
	for _, tc := range []struct{ pl, id string }{
		{pl.ID, "b"}, {pl.ID, "missing"}, {"nope", "a"}, {pl.ID, ""}, {"", "a"},
	} {
		if err := st.MoveTrackToPosition(tc.pl, tc.id, 2); err != nil {
			t.Fatalf("no-op %+v: %v", tc, err)
		}
	}
	if got := trackIDs(); got != "c,a,b,d" {
		t.Fatalf("after no-ops = %s", got)
	}
}
