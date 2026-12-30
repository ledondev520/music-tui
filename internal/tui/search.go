package tui

import (
	"strings"

	"github.com/lonsty/music-tui/internal/library"
)

// searchField identifies the field selected by a search prefix.
type searchField int

const (
	searchFieldAny searchField = iota
	searchFieldArtist
	searchFieldAlbum
	searchFieldTitle
	searchFieldFormat
	searchFieldGenre
	searchFieldYear
)

// parseSearchQuery splits the raw query into an optional field prefix and the
// lower-cased search term.  Prefixes are: s: artist, a: album, t: title,
// f: format, g: genre, y: year.  Unknown prefixes are treated as plain text.
func parseSearchQuery(raw string) (searchField, string) {
	raw = strings.ToLower(strings.TrimSpace(raw))
	switch {
	case strings.HasPrefix(raw, "s:"):
		return searchFieldArtist, strings.TrimSpace(strings.TrimPrefix(raw, "s:"))
	case strings.HasPrefix(raw, "a:"):
		return searchFieldAlbum, strings.TrimSpace(strings.TrimPrefix(raw, "a:"))
	case strings.HasPrefix(raw, "t:"):
		return searchFieldTitle, strings.TrimSpace(strings.TrimPrefix(raw, "t:"))
	case strings.HasPrefix(raw, "f:"):
		return searchFieldFormat, strings.TrimSpace(strings.TrimPrefix(raw, "f:"))
	case strings.HasPrefix(raw, "g:"):
		return searchFieldGenre, strings.TrimSpace(strings.TrimPrefix(raw, "g:"))
	case strings.HasPrefix(raw, "y:"):
		return searchFieldYear, strings.TrimSpace(strings.TrimPrefix(raw, "y:"))
	default:
		return searchFieldAny, raw
	}
}

// isASCII reports whether s contains no byte >= 0x80.
func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// containsFold reports whether s contains the lower-cased query q
// case-insensitively. ASCII strings are scanned byte-wise without allocating;
// non-ASCII strings fall back to strings.Contains(strings.ToLower(s), q).
func containsFold(s, q string) bool {
	return containsFoldPre(s, q, isASCII(q))
}

// containsFoldPre is containsFold with the query's ASCII-ness precomputed by
// the caller (the query is constant across a whole library scan).
func containsFoldPre(s, q string, qASCII bool) bool {
	if q == "" {
		return true
	}
	if !qASCII || !isASCII(s) {
		return strings.Contains(strings.ToLower(s), q)
	}
	n := len(q)
	if n > len(s) {
		return false
	}
	q0 := q[0]
	for i := 0; i+n <= len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != q0 {
			continue
		}
		match := true
		for j := 1; j < n; j++ {
			c := s[i+j]
			if c >= 'A' && c <= 'Z' {
				c += 'a' - 'A'
			}
			if c != q[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

// trackMatchesQuery reports whether t matches the parsed search query.
// q is expected to be lower-cased by parseSearchQuery.
func trackMatchesQuery(t library.Track, field searchField, q string) bool {
	return trackMatchesQueryPre(t, field, q, isASCII(q))
}

// trackMatchesQueryPre is trackMatchesQuery with the query's ASCII-ness
// precomputed once per scan.
func trackMatchesQueryPre(t library.Track, field searchField, q string, qASCII bool) bool {
	if q == "" {
		return true
	}
	switch field {
	case searchFieldArtist:
		return containsFoldPre(t.Artist, q, qASCII) || containsFoldPre(t.AlbumArtist, q, qASCII)
	case searchFieldAlbum:
		return containsFoldPre(t.Album, q, qASCII)
	case searchFieldTitle:
		return containsFoldPre(t.DisplayTitle(), q, qASCII)
	case searchFieldFormat:
		return containsFoldPre(t.Format(), q, qASCII)
	case searchFieldGenre:
		return containsFoldPre(t.Genre, q, qASCII)
	case searchFieldYear:
		return containsFoldPre(t.Year, q, qASCII)
	default:
		return containsFoldPre(t.DisplayTitle(), q, qASCII) ||
			containsFoldPre(t.Artist, q, qASCII) ||
			containsFoldPre(t.AlbumArtist, q, qASCII) ||
			containsFoldPre(t.Album, q, qASCII)
	}
}

// matchTrackQuery reports whether t matches the raw search query using the
// shared search semantics (field prefixes plus the default title / artist /
// album-artist / album match).  It is the entry point used by the queue and
// recently-played overlay filters so every search surface behaves the same.
func matchTrackQuery(t library.Track, raw string) bool {
	field, q := parseSearchQuery(raw)
	return trackMatchesQuery(t, field, q)
}

// selectTrackIndices filters tracks by the raw query and the active format
// preference, returning positions into tracks.  It is shared by the Local tab
// search and the add-to-playlist panel so both use identical semantics.
//
// The scan works on positions only: tracks are never copied, and the format
// preference is applied to the position list rather than to a materialised
// slice of Track values.
func selectTrackIndices(tracks []library.Track, raw string, pref formatPreference) []int {
	field, q := parseSearchQuery(raw)
	qASCII := isASCII(q)

	positions := make([]int, 0, len(tracks))
	for i := range tracks {
		if trackMatchesQueryPre(tracks[i], field, q, qASCII) {
			positions = append(positions, i)
		}
	}
	return applyFormatPreferenceIndices(tracks, positions, pref)
}

// selectDrilldownIndices filters the full track slice restricted to the
// track IDs of a drilled-down group.  It returns positions into tracks
// directly, avoiding the intermediate copy and ID remapping of the generic
// path.
func selectDrilldownIndices(tracks []library.Track, ids map[string]bool, raw string, pref formatPreference) []int {
	field, q := parseSearchQuery(raw)
	qASCII := isASCII(q)

	positions := make([]int, 0, len(ids))
	for i := range tracks {
		if !ids[tracks[i].ID] {
			continue
		}
		if trackMatchesQueryPre(tracks[i], field, q, qASCII) {
			positions = append(positions, i)
		}
	}
	return applyFormatPreferenceIndices(tracks, positions, pref)
}
