package store

import (
	"fmt"
	"time"

	"github.com/lonsty/music-tui/internal/library"
)

// PlayHistoryLimit is the maximum number of distinct tracks kept in the
// recently-played history.
const PlayHistoryLimit = 200

// RecordPlay records a successful play of trackID and trims the history to
// the most recent PlayHistoryLimit entries.  Repeated plays of the same track
// keep only the newest row, so the track moves to the front of the history.
func (s *Store) RecordPlay(trackID string) error {
	return s.RecordPlayAt(trackID, time.Now())
}

// RecordPlayAt is RecordPlay with an explicit timestamp (used by tests).
func (s *Store) RecordPlayAt(trackID string, at time.Time) error {
	if trackID == "" {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("record play begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`DELETE FROM play_history WHERE track_id = ?`, trackID); err != nil {
		return fmt.Errorf("record play dedup: %w", err)
	}
	if _, err := tx.Exec(
		`INSERT INTO play_history(track_id, played_at) VALUES (?, ?)`,
		trackID, at.UnixNano(),
	); err != nil {
		return fmt.Errorf("record play insert: %w", err)
	}
	if _, err := tx.Exec(
		`DELETE FROM play_history WHERE id NOT IN (
			SELECT id FROM play_history ORDER BY played_at DESC, id DESC LIMIT ?
		)`, PlayHistoryLimit,
	); err != nil {
		return fmt.Errorf("record play trim: %w", err)
	}
	return tx.Commit()
}

// RecentTracks returns up to limit most recently played tracks, newest first.
// Tracks that no longer exist in the library are skipped via the JOIN.
// limit <= 0 returns up to PlayHistoryLimit tracks.
func (s *Store) RecentTracks(limit int) ([]library.Track, error) {
	if limit <= 0 {
		limit = PlayHistoryLimit
	}
	rows, err := s.db.Query(`
		SELECT t.id, t.path, t.title, t.artist, t.album_artist, t.album,
		       t.year, t.track_number, t.genre, t.comment,
		       t.duration_ms, t.cover_path, t.format
		FROM play_history ph
		INNER JOIN tracks t ON t.id = ph.track_id
		GROUP BY ph.track_id
		ORDER BY MAX(ph.played_at) DESC, MAX(ph.id) DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("recent tracks: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var tracks []library.Track
	for rows.Next() {
		var t library.Track
		var durationMs int64
		if err := rows.Scan(
			&t.ID, &t.Path, &t.Title, &t.Artist, &t.AlbumArtist, &t.Album,
			&t.Year, &t.TrackNumber, &t.Genre, &t.Comment,
			&durationMs, &t.CoverPath, &t.FileFormat,
		); err != nil {
			return nil, fmt.Errorf("scan recent track: %w", err)
		}
		t.Duration = time.Duration(durationMs) * time.Millisecond
		tracks = append(tracks, t)
	}
	return tracks, rows.Err()
}

// ClearHistory removes every play-history row.  Tracks, playlists and
// settings are unaffected.
func (s *Store) ClearHistory() error {
	if _, err := s.db.Exec(`DELETE FROM play_history`); err != nil {
		return fmt.Errorf("clear history: %w", err)
	}
	return nil
}

// HistoryCount returns the number of play-history rows (including rows that
// point at tracks no longer in the library).
func (s *Store) HistoryCount() (int, error) {
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM play_history`).Scan(&n); err != nil {
		return 0, fmt.Errorf("history count: %w", err)
	}
	return n, nil
}
