package library

import (
	"sort"
	"strings"
)

// DuplicateIdentity returns the canonical song identity used both by playlist
// deduplication and the duplicate report: the lower-cased display artist,
// album and display title joined by NUL bytes.
func DuplicateIdentity(tr Track) string {
	return strings.ToLower(tr.DisplayArtist()) + "\x00" +
		strings.ToLower(tr.Album) + "\x00" +
		strings.ToLower(tr.DisplayTitle())
}

// DuplicateGroup is one set of tracks sharing DuplicateIdentity, with the
// member tracks kept in the given order and BestIndex pointing at the
// highest-quality member.
type DuplicateGroup struct {
	Tracks    []Track
	BestIndex int
}

// DuplicateGroups groups tracks by DuplicateIdentity and returns the groups
// with two or more members, sorted by lower-cased display artist, album and
// title.  Members stay in input order.
func DuplicateGroups(tracks []Track) []DuplicateGroup {
	if len(tracks) == 0 {
		return nil
	}
	byKey := make(map[string]int, len(tracks))
	groups := make([]DuplicateGroup, 0)
	for _, tr := range tracks {
		key := DuplicateIdentity(tr)
		gi, ok := byKey[key]
		if !ok {
			byKey[key] = len(groups)
			groups = append(groups, DuplicateGroup{Tracks: []Track{tr}})
			continue
		}
		g := &groups[gi]
		g.Tracks = append(g.Tracks, tr)
		if QualityOf(tr.Format()) > QualityOf(g.Tracks[g.BestIndex].Format()) {
			g.BestIndex = len(g.Tracks) - 1
		}
	}
	dups := make([]DuplicateGroup, 0, len(groups))
	for i := range groups {
		if len(groups[i].Tracks) >= 2 {
			dups = append(dups, groups[i])
		}
	}
	// Sort by the lower-cased duplicate identity (artist NUL album NUL title,
	// matching the CLI duplicate report's historical order).
	sort.SliceStable(dups, func(i, j int) bool {
		return DuplicateIdentity(dups[i].Tracks[0]) < DuplicateIdentity(dups[j].Tracks[0])
	})
	return dups
}
