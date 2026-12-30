package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

// legacyContainsFoldPre is the pre-optimisation reference implementation.
func legacyContainsFoldPre(s, q string, qASCII bool) bool {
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

func TestContainsFoldPreMatchesLegacy(t *testing.T) {
	fields := []string{
		"", "a", "A", "z", "Z", "ab", "AB", "aB", "Ab", "abc", "ABC", "xabc", "xxABCxx",
		"Kind of Blue", "kind of blue", "KIND OF BLUE", "Miles Davis", "FLAC", "flac",
		"track 99", "Track 99", "TRACK 99", "1999", "日本語", "Café", "CAFÉ",
		"aAaAaA", "zZzZ", "the quick brown fox", "THE QUICK BROWN FOX",
	}
	queries := []string{
		"a", "A", "ab", "AB", "abc", "abcx", "kind", "Kind", "KIND", "of blue", "OF BLUE",
		"flac", "FLAC", "track", "99", "café", "CAFÉ", "日本語", "z", "zz", "fox", "FOX",
		"the quick", "QUICK BROWN", "missing", "", "aA", "Zz",
	}
	for _, s := range fields {
		for _, q := range queries {
			qLower := strings.ToLower(q)
			for _, qa := range []bool{isASCII(qLower), false} {
				want := legacyContainsFoldPre(s, qLower, qa)
				got := containsFoldPre(s, qLower, qa)
				if got != want {
					t.Fatalf("containsFoldPre(%q, %q, %v) = %v, want %v", s, qLower, qa, got, want)
				}
				// Also exercise a raw (non-lowercased) query through containsFold.
				if !isASCII(q) || q == strings.ToLower(q) {
					if containsFold(s, strings.ToLower(q)) != want && isASCII(q) {
						t.Fatalf("containsFold(%q, %q) mismatch", s, q)
					}
				}
			}
		}
	}
}

func TestFilteredIdentityFastPath(t *testing.T) {
	tracks := make([]library.Track, 50)
	for i := range tracks {
		tracks[i] = library.Track{ID: fmt.Sprintf("id-%d", i), Title: fmt.Sprintf("Track %d", i), Artist: "Artist", Album: "Album"}
	}
	a := testApp(tracks...)
	if !a.posByIdentity {
		t.Fatal("unfiltered view should use the identity fast path")
	}
	for _, i := range []int{0, 17, 49} {
		if got := a.filteredPos(fmt.Sprintf("id-%d", i)); got != i {
			t.Fatalf("identity filteredPos(id-%d) = %d, want %d", i, got, i)
		}
	}
	if got := a.filteredPos("missing"); got != -1 {
		t.Fatalf("identity filteredPos(missing) = %d, want -1", got)
	}

	// A real filter builds the map and remaps positions.  Give one track a
	// distinct artist so the result is a proper subset (not the identity).
	a.tracks[3].Artist = "Other"
	a.searchInput.SetValue("s:other")
	a.lastQuery = ""
	a.applyFilter()
	if a.posByIdentity || a.posByID == nil {
		t.Fatalf("filtered view: identity=%v map=%v", a.posByIdentity, a.posByID != nil)
	}
	if got := a.filteredPos("id-3"); got != 0 {
		t.Fatalf("filteredPos(id-3) = %d, want 0", got)
	}
	// Clearing the filter returns to the identity path and reuses trackPosByID.
	a.searchInput.SetValue("")
	a.applyFilter()
	if !a.posByIdentity || a.posByID != nil {
		t.Fatalf("cleared view: identity=%v map=%v", a.posByIdentity, a.posByID != nil)
	}
	if got := a.filteredPos("id-10"); got != 10 {
		t.Fatalf("cleared filteredPos(id-10) = %d, want 10", got)
	}
}

func TestFilteredPosMapReuseAcrossFilters(t *testing.T) {
	tracks := make([]library.Track, 30)
	for i := range tracks {
		tracks[i] = library.Track{ID: fmt.Sprintf("id-%d", i), Title: fmt.Sprintf("Track %d", i)}
	}
	a := testApp(tracks...)
	for i := range a.tracks {
		a.tracks[i].Artist = "Artist"
	}
	a.tracks[2].Artist = "Solo"
	a.tracks[25].Artist = "Solo"
	a.searchInput.SetValue("s:solo")
	a.lastQuery = ""
	a.applyFilter()
	first := a.posByID
	a.tracks[25].Artist = "Other"
	a.searchInput.SetValue("s:solo")
	a.lastQuery = ""
	a.applyFilter()
	if len(a.posByID) == 0 || a.filteredPos("id-2") != 0 {
		t.Fatalf("second filter map broken: %+v", a.posByID)
	}
	if fmt.Sprintf("%p", first) != fmt.Sprintf("%p", a.posByID) {
		t.Log("map reallocated (acceptable but unexpected for equal capacity)")
	}
}
