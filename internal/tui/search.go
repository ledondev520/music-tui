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
)

// parseSearchQuery splits the raw query into an optional field prefix and the
// lower-cased search term.  Prefixes are: s: artist, a: album, t: title,
// f: format.  Unknown prefixes are treated as plain text.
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
	default:
		return searchFieldAny, raw
	}
}

// containsFold reports whether s contains the lower-cased query q
// case-insensitively. ASCII strings are scanned byte-wise without allocating;
// non-ASCII strings fall back to strings.Contains(strings.ToLower(s), q).
func containsFold(s, q string) bool {
	if q == "" {
		return true
	}
	ascii := true
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			ascii = false
			break
		}
	}
	for i := 0; i < len(q); i++ {
		if q[i] >= 0x80 {
			ascii = false
			break
		}
	}
	if !ascii {
		return strings.Contains(strings.ToLower(s), q)
	}
	n := len(q)
	for i := 0; i+n <= len(s); i++ {
		match := true
		for j := 0; j < n; j++ {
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
	if q == "" {
		return true
	}
	switch field {
	case searchFieldArtist:
		return containsFold(t.Artist, q) || containsFold(t.AlbumArtist, q)
	case searchFieldAlbum:
		return containsFold(t.Album, q)
	case searchFieldTitle:
		return containsFold(t.DisplayTitle(), q)
	case searchFieldFormat:
		return containsFold(t.Format(), q)
	default:
		return containsFold(t.DisplayTitle(), q) ||
			containsFold(t.Artist, q) ||
			containsFold(t.AlbumArtist, q) ||
			containsFold(t.Album, q)
	}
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

	positions := make([]int, 0, len(tracks))
	for i := range tracks {
		if trackMatchesQuery(tracks[i], field, q) {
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

	positions := make([]int, 0, len(ids))
	for i := range tracks {
		if !ids[tracks[i].ID] {
			continue
		}
		if trackMatchesQuery(tracks[i], field, q) {
			positions = append(positions, i)
		}
	}
	return applyFormatPreferenceIndices(tracks, positions, pref)
}
