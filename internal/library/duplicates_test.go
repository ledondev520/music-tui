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

func TestDuplicateGroupsSortsAndPicksBest(t *testing.T) {
	tracks := []Track{
		{ID: "a", Title: "Beta", Artist: "Zed", Album: "One", FileFormat: "MP3"},
		{ID: "b", Title: "Alpha", Artist: "Ann", Album: "Two", FileFormat: "MP3"},
		{ID: "c", Title: "Alpha", Artist: "Ann", Album: "Two", FileFormat: "FLAC"},
		{ID: "d", Title: "Beta", Artist: "Zed", Album: "One", FileFormat: "WAV"},
		{ID: "e", Title: "Unique", Artist: "Ann", Album: "Two", FileFormat: "FLAC"},
	}
	groups := DuplicateGroups(tracks)
	if len(groups) != 2 {
		t.Fatalf("groups = %d, want 2", len(groups))
	}
	if groups[0].Tracks[0].Title != "Alpha" || groups[1].Tracks[0].Title != "Beta" {
		t.Fatalf("order = %q, %q", groups[0].Tracks[0].Title, groups[1].Tracks[0].Title)
	}
	if groups[0].BestIndex != 1 || groups[0].Tracks[groups[0].BestIndex].ID != "c" {
		t.Fatalf("alpha best = %d (%s), want index 1 (c)", groups[0].BestIndex, groups[0].Tracks[groups[0].BestIndex].ID)
	}
	if groups[1].BestIndex != 1 || groups[1].Tracks[groups[1].BestIndex].ID != "d" {
		t.Fatalf("beta best = %d, want index 1", groups[1].BestIndex)
	}
	if got := DuplicateGroups(nil); got != nil {
		t.Fatalf("nil tracks = %v, want nil", got)
	}
	if got := DuplicateGroups(tracks[4:]); len(got) != 0 {
		t.Fatalf("unique tracks = %v, want empty", got)
	}
}
