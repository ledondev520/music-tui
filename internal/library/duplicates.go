package library

import "strings"

// DuplicateIdentity returns the canonical song identity used both by playlist
// deduplication and the duplicate report: the lower-cased display artist,
// album and display title joined by NUL bytes.
func DuplicateIdentity(tr Track) string {
	return strings.ToLower(tr.DisplayArtist()) + "\x00" +
		strings.ToLower(tr.Album) + "\x00" +
		strings.ToLower(tr.DisplayTitle())
}
