package library

import "testing"

func TestDuplicateIdentity(t *testing.T) {
	a := Track{Title: "Song", Artist: "Artist", Album: "Album", Path: "/m/a.mp3"}
	b := Track{Title: "SONG", Artist: "ARTIST", Album: "album", Path: "/m/b.flac"}
	if DuplicateIdentity(a) != DuplicateIdentity(b) {
		t.Fatalf("case variants differ: %q vs %q", DuplicateIdentity(a), DuplicateIdentity(b))
	}
	// Missing artist falls back to DisplayArtist's "Unknown Artist" label and a
	// missing title falls back to the file base name.
	c := Track{Path: "/m/Fallback.flac"}
	if got, want := DuplicateIdentity(c), "unknown artist\x00\x00fallback"; got != want {
		t.Fatalf("fallback identity = %q, want %q", got, want)
	}
	// Different albums produce different identities.
	d := Track{Title: "Song", Artist: "Artist", Album: "Other", Path: "/m/a.mp3"}
	if DuplicateIdentity(a) == DuplicateIdentity(d) {
		t.Fatal("different albums must not share an identity")
	}
}
