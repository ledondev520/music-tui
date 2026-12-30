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
	if n == 1 {
		q0 := q[0]
		if q0 >= 'a' && q0 <= 'z' {
			return strings.IndexByte(s, q0) >= 0 || strings.IndexByte(s, q0-('a'-'A')) >= 0
		}
		return strings.IndexByte(s, q0) >= 0
	}
	// Locate the first query byte in either case with IndexByte (SIMD scan),
	// then verify the remaining n-1 bytes with case folding.
	q0 := q[0]
	upper := byte(0)
	if q0 >= 'a' && q0 <= 'z' {
		upper = q0 - ('a' - 'A')
	}
	from := 0
	for from+n <= len(s) {
		lo := strings.IndexByte(s[from:], q0)
		hi := -1
		if upper != 0 {
			hi = strings.IndexByte(s[from:], upper)
		}
		if lo < 0 && hi < 0 {
			return false
		}
		off := lo
		if lo < 0 || (hi >= 0 && hi < lo) {
			off = hi
		}
		i := from + off
		if i+n > len(s) {
			return false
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
		from = i + 1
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

// searchToken is one whitespace-delimited term of a multi-token search
// query, with its optional field prefix already parsed.
type searchToken struct {
	field searchField
	term  string
}

// tokenizeSearch splits raw into AND-ed search tokens.  Whitespace outside
// double quotes separates tokens; quote characters are dropped and whitespace
// inside a quoted phrase collapses to a single space so phrases such as
// "kind of blue" stay one token.  Each token is then parsed with the
// field-prefix rules of parseSearchQuery.  Empty terms yield no token; a bare
// prefix followed by another token (e.g. "g: jazz") carries its field onto
// that token, while a trailing bare prefix is ignored.
func tokenizeSearch(raw string) []searchToken {
	raw = strings.ToLower(strings.TrimSpace(raw))
	if raw == "" {
		return nil
	}
	var tokens []searchToken
	var buf []byte
	inQuote := false
	pending := searchFieldAny
	flush := func() {
		if len(buf) == 0 {
			return
		}
		text := string(buf)
		buf = buf[:0]
		field, term := parseSearchQuery(text)
		if term == "" {
			// Bare prefix (e.g. "g:"): carry it to the next token.
			if field != searchFieldAny {
				pending = field
			}
			return
		}
		if field == searchFieldAny && pending != searchFieldAny {
			field = pending
		}
		// A token with its own prefix supersedes any carried prefix.
		pending = searchFieldAny
		tokens = append(tokens, searchToken{field: field, term: term})
	}
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		switch {
		case c == '"':
			inQuote = !inQuote
		case (c == ' ' || c == '\t' || c == '\n' || c == '\r') && !inQuote:
			flush()
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			// Whitespace inside a quoted phrase collapses to one space.
			if n := len(buf); n > 0 && buf[n-1] != ' ' {
				buf = append(buf, ' ')
			}
		default:
			buf = append(buf, c)
		}
	}
	flush()
	// Trim any trailing space left by a quoted phrase ending in whitespace.
	for i := range tokens {
		tokens[i].term = strings.TrimSpace(tokens[i].term)
	}
	return tokens
}

// TrackMatchesTokens reports whether t matches every token of a parsed
// multi-token query.  The ascii slice, when non-nil, must hold the
// precomputed isASCII flag for each token term.
func trackMatchesTokens(t library.Track, tokens []searchToken, ascii []bool) bool {
	for i, tok := range tokens {
		qASCII := false
		if i < len(ascii) {
			qASCII = ascii[i]
		} else {
			qASCII = isASCII(tok.term)
		}
		if !trackMatchesQueryPre(t, tok.field, tok.term, qASCII) {
			return false
		}
	}
	return true
}

// tokenASCIIFlags precomputes isASCII for every token term once per scan.
func tokenASCIIFlags(tokens []searchToken) []bool {
	if len(tokens) == 0 {
		return nil
	}
	flags := make([]bool, len(tokens))
	for i, tok := range tokens {
		flags[i] = isASCII(tok.term)
	}
	return flags
}

// matchTrackQuery reports whether t matches the raw search query using the
// shared search semantics (field prefixes plus the default title / artist /
// album-artist / album match, AND-ed across whitespace-separated tokens).  It
// is the entry point used by the queue, recently-played and top-played
// overlay filters so every search surface behaves the same.
func matchTrackQuery(t library.Track, raw string) bool {
	tokens := tokenizeSearch(raw)
	if len(tokens) == 0 {
		return true
	}
	return trackMatchesTokens(t, tokens, tokenASCIIFlags(tokens))
}

// selectTrackIndices filters tracks by the raw query and the active format
// preference, returning positions into tracks.  It is shared by the Local tab
// search and the add-to-playlist panel so both use identical semantics.
//
// The scan works on positions only: tracks are never copied, and the format
// preference is applied to the position list rather than to a materialised
// slice of Track values.
func selectTrackIndices(tracks []library.Track, raw string, pref formatPreference) []int {
	tokens := tokenizeSearch(raw)
	flags := tokenASCIIFlags(tokens)

	positions := make([]int, 0, len(tracks))
	for i := range tracks {
		if trackMatchesTokens(tracks[i], tokens, flags) {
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
	tokens := tokenizeSearch(raw)
	flags := tokenASCIIFlags(tokens)

	positions := make([]int, 0, len(ids))
	for i := range tracks {
		if !ids[tracks[i].ID] {
			continue
		}
		if trackMatchesTokens(tracks[i], tokens, flags) {
			positions = append(positions, i)
		}
	}
	return applyFormatPreferenceIndices(tracks, positions, pref)
}
