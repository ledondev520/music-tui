package main

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// formatTotalDuration renders a duration as H:MM:SS with the hours
// unpadded and minutes/seconds two digits.
func formatTotalDuration(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	total := int64(d / time.Second)
	h := total / 3600
	m := (total % 3600) / 60
	s := total % 60
	return fmt.Sprintf("%d:%02d:%02d", h, m, s)
}

// lookupTrackByPath finds the first library track whose cleaned path matches.
// It reports a readable error on stderr and ok=false when the path is unknown.

// cliTrackArtist returns the sanitised artist label used in CLI listings,
// falling back to the album artist when the track has none.
func cliTrackArtist(tr *library.Track) string {
	if tr.Artist != "" {
		return library.SanitizeDisplayText(tr.Artist)
	}
	if tr.AlbumArtist != "" {
		return library.SanitizeDisplayText(tr.AlbumArtist)
	}
	return ""
}

// validSortByField reports whether field is one of the library sort order keys.
func validSortByField(field string) bool {
	switch field {
	case "artist_album", "title", "album", "year", "duration", "format", "added":
		return true
	}
	return false
}

// validLyricsOffsetSortBy reports whether field is one of the sort keys for
// --list-lyrics-offsets[-json]: path (default), offset or id.
func validLyricsOffsetSortBy(field string) bool {
	switch strings.TrimSpace(field) {
	case "path", "offset", "id":
		return true
	}
	return false
}

// validPlaylistSortBy reports whether field is one of the sort keys for
// --list-playlists[-json]: name, tracks, duration or added.
func validPlaylistSortBy(field string) bool {
	switch strings.TrimSpace(field) {
	case "name", "tracks", "duration", "added":
		return true
	}
	return false
}

// sortPlaylistList reorders playlists in place for --list-playlists[-json].
// A blank field keeps the display order (Favorites first).  Ties keep the
// display order because the sort is stable.
func sortPlaylistList(pls []store.Playlist, sortBy string) {
	field := strings.TrimSpace(sortBy)
	if field == "" {
		return
	}
	switch field {
	case "name":
		sort.SliceStable(pls, func(i, j int) bool {
			fi, fj := pls[i].ID == store.FavoritesPlaylistID, pls[j].ID == store.FavoritesPlaylistID
			if fi != fj {
				return fi
			}
			return strings.ToLower(pls[i].Name) < strings.ToLower(pls[j].Name)
		})
	case "tracks":
		sort.SliceStable(pls, func(i, j int) bool {
			return pls[i].TrackCount > pls[j].TrackCount
		})
	case "duration":
		sort.SliceStable(pls, func(i, j int) bool {
			return pls[i].TotalDuration > pls[j].TotalDuration
		})
	case "added":
		sort.SliceStable(pls, func(i, j int) bool {
			a, b := pls[i].CreatedAt, pls[j].CreatedAt
			if a.IsZero() != b.IsZero() {
				return b.IsZero()
			}
			return a.Before(b)
		})
	}
}

// applyLimitPlaylists keeps the first limit playlists; a non-positive limit
// keeps all of them.
func applyLimitPlaylists(pls []store.Playlist, limit int) []store.Playlist {
	if limit > 0 && limit < len(pls) {
		return pls[:limit]
	}
	return pls
}

// runSortPlaylist reorders the named playlist's tracks with the shared
// library sort semantics and persists the new order.

// playlistDisplayName returns the user-facing name for a playlist, mapping
// the built-in favorites ID to "Favorites".
func playlistDisplayName(pl store.Playlist) string {
	if pl.ID == store.FavoritesPlaylistID {
		return "Favorites"
	}
	return pl.Name
}

// runQueueFromPlaylist queues the named playlist's tracks in playlist order,
// skipping IDs already queued.  front=false appends to the tail; front=true
// inserts the fresh IDs (in playlist order) at the head of the queue.  It
// prints "Queued N tracks from <name>".

// jsonTrackFormat returns the track format for JSON output, using "Unknown"
// when the format cannot be determined.
func jsonTrackFormat(tr *library.Track) string {
	if f := tr.Format(); f != "" {
		return f
	}
	return "Unknown"
}

// jsonTimePtr renders a non-zero time as UTC RFC3339, or nil for zero times.
func jsonTimePtr(t time.Time) *string {
	if t.IsZero() {
		return nil
	}
	s := t.UTC().Format(time.RFC3339)
	return &s
}

// runHistoryJSON prints the recently played tracks as a JSON array in the
// same newest-first order as --history.  An empty history prints [].
