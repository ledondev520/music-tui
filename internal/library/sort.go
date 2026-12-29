package library

import (
	"sort"
	"strconv"
	"strings"
)

// SortByArtistAlbum sorts tracks in-place by the standard music-library order:
//
//  1. Album Artist  (falls back to Artist when empty; both empty → "")
//  2. Year          (ascending; tracks without a year sort last)
//  3. Album
//  4. Track number  (numeric part of the TRCK tag, e.g. "3/12" → 3)
//  5. Title         (tie-breaker)
//
// The comparison keys exactly match the SQLite expressions in allTracksQuery
// and idx_tracks_order (empty strings rather than display fallbacks, and
// ASCII-only case folding matching SQLite LOWER()), so a list loaded from the
// database is already in this order and never reorders on the next sort.
func SortByArtistAlbum(tracks []Track) {
	if len(tracks) < 2 {
		return
	}
	keys := make([]sortKey, len(tracks))
	for i := range tracks {
		keys[i] = makeSortKey(&tracks[i])
	}
	order := make([]int, len(tracks))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool {
		return sortKeyLess(&keys[order[i]], &keys[order[j]])
	})
	sorted := make([]Track, len(tracks))
	for i, src := range order {
		sorted[i] = tracks[src]
	}
	copy(tracks, sorted)
}

// sortKey holds the pre-computed comparison keys for one track.  Computing
// them once before sorting avoids rebuilding strings and parsing numbers on
// every one of the O(n log n) comparisons.
type sortKey struct {
	artist string
	album  string
	title  string
	year   int
	track  int
}

func makeSortKey(t *Track) sortKey {
	return sortKey{
		artist: sortArtistKey(t),
		album:  foldASCII(t.Album),
		title:  foldASCII(t.Title),
		year:   normaliseYear(t.Year),
		track:  trackNum(t.TrackNumber),
	}
}

// sortKeyLess implements the standard music-library ordering on pre-computed
// keys, matching the SQLite ORDER BY expressions in allTracksQuery.
func sortKeyLess(a, b *sortKey) bool {
	// 1. Album artist
	if a.artist != b.artist {
		return a.artist < b.artist
	}

	// 2. Year (ascending; empty year sorts after real years)
	if a.year != b.year {
		if a.year == 0 {
			return false // a has no year → sort later
		}
		if b.year == 0 {
			return true // b has no year → sort later
		}
		return a.year < b.year
	}

	// 3. Album
	if a.album != b.album {
		return a.album < b.album
	}

	// 4. Track number
	if a.track != b.track {
		if a.track == 0 {
			return false
		}
		if b.track == 0 {
			return true
		}
		return a.track < b.track
	}

	// 5. Title
	return a.title < b.title
}

// sortArtistKey mirrors the SQL sort expression
// LOWER(COALESCE(NULLIF(album_artist,”), artist, ”)): album artist, then
// artist, then the empty string.  It intentionally does not use
// DisplayAlbumArtist's "Unknown Artist" fallback so untagged tracks sort the
// same way in memory and in SQLite.
func sortArtistKey(t *Track) string {
	artist := t.AlbumArtist
	if artist == "" {
		artist = t.Artist
	}
	return foldASCII(artist)
}

// foldASCII lower-cases ASCII letters only, matching SQLite's LOWER()
// function.  Non-ASCII runes are left untouched so in-memory and SQL sorting
// agree on every input.
func foldASCII(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			if b.Len() == 0 {
				b.Grow(len(s))
				b.WriteString(s[:i])
			}
			b.WriteByte(c + ('a' - 'A'))
			continue
		}
		if b.Len() > 0 {
			b.WriteByte(c)
		}
	}
	if b.Len() == 0 {
		return s
	}
	return b.String()
}

// normaliseYear converts a year string like "2003", "2003-01-15", or "" to an
// integer for comparison.  Returns 0 when the string is empty or unparseable.
func normaliseYear(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	// ID3 TDRC can be "YYYY-MM-DD"; take only the year part.
	if len(s) > 4 {
		s = s[:4]
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}

// trackNum extracts the numeric track index from a TRCK value like "3" or
// "3/12".  Returns 0 when the string is empty or unparseable.
func trackNum(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	if idx := strings.Index(s, "/"); idx != -1 {
		s = s[:idx]
	}
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0
	}
	return n
}
