package library

import "testing"

func TestLibraryMatchTrackQuerySemantics(t *testing.T) {
	tr := Track{
		Title:       "Kind of Blue",
		Artist:      "Miles Davis",
		AlbumArtist: "Miles Davis",
		Album:       "Kind of Blue",
		Genre:       "Jazz",
		Year:        "1959",
		FileFormat:  "FLAC",
		Path:        "/m/kob.flac",
	}
	match := []string{
		"blue",
		"miles blue",
		"s:miles t:blue",
		"g:jazz y:1959",
		`a:"kind of blue"`,
		"f:flac",
		"G:JAZZ",
		"g: jazz",
	}
	if !MatchTrackQuery(tr, match[0]) || !MatchTrackQuery(tr, match[1]) ||
		!MatchTrackQuery(tr, match[2]) || !MatchTrackQuery(tr, match[3]) ||
		!MatchTrackQuery(tr, match[4]) || !MatchTrackQuery(tr, match[5]) ||
		!MatchTrackQuery(tr, match[6]) || !MatchTrackQuery(tr, match[7]) {
		t.Fatal("expected shared search semantics to match")
	}
	for _, q := range []string{"s:coltrane", "y:1960", `"blue kind"`, "blue zzz"} {
		if MatchTrackQuery(tr, q) {
			t.Fatalf("query %q unexpectedly matched", q)
		}
	}
	// Empty query matches everything, consistent with the TUI filters.
	if !MatchTrackQuery(tr, "   ") {
		t.Fatal("blank query should match")
	}
	// Title falls back to the file name when metadata is empty.
	bare := Track{Path: "/m/night train.mp3", Artist: "A"}
	if !MatchTrackQuery(bare, "t:night") {
		t.Fatal("title fallback did not match")
	}
	// Non-ASCII query uses the folded fallback path.
	uni := Track{Title: "Über Song", Artist: "Ärtist"}
	if !MatchTrackQuery(uni, "über") || !MatchTrackQuery(uni, "s:ärtist") {
		t.Fatal("non-ASCII match failed")
	}
}

func TestTokenizeSearchLibrary(t *testing.T) {
	got := TokenizeSearch(`s:miles "kind of blue" y:1959`)
	if len(got) != 3 {
		t.Fatalf("tokens = %+v, want 3", got)
	}
	if got[0].Field != SearchFieldArtist || got[0].Term != "miles" {
		t.Fatalf("token0 = %+v", got[0])
	}
	if got[1].Field != SearchFieldAny || got[1].Term != "kind of blue" {
		t.Fatalf("token1 = %+v", got[1])
	}
	if got[2].Field != SearchFieldYear || got[2].Term != "1959" {
		t.Fatalf("token2 = %+v", got[2])
	}
	if TokenizeSearch("   ") != nil {
		t.Fatal("blank query should yield nil tokens")
	}
}

func TestContainsFoldAndTrackMatchesQuery(t *testing.T) {
	if !ContainsFold("Hello World", "world") || ContainsFold("Hello World", "planet") {
		t.Fatal("ContainsFold ASCII match failed")
	}
	if !ContainsFold("Übermensch", "über") || ContainsFold("Übermensch", "uber") {
		t.Fatal("ContainsFold non-ASCII match failed")
	}
	tr := Track{Title: "Blue in Green", Artist: "Miles Davis", AlbumArtist: "Miles Davis", Album: "Kind of Blue", Genre: "Jazz", Year: "1959", Path: "/m/a.flac"}
	cases := []struct {
		field SearchField
		q     string
		want  bool
	}{
		{SearchFieldArtist, "miles", true},
		{SearchFieldArtist, "coltrane", false},
		{SearchFieldAlbum, "kind of blue", true},
		{SearchFieldTitle, "green", true},
		{SearchFieldFormat, "flac", true},
		{SearchFieldGenre, "jazz", true},
		{SearchFieldYear, "1959", true},
		{SearchFieldYear, "1960", false},
		{SearchFieldAny, "miles", true},
		{SearchFieldAny, "nothinghere", false},
		{SearchFieldTitle, "", true},
	}
	for _, c := range cases {
		if got := TrackMatchesQuery(tr, c.field, c.q); got != c.want {
			t.Errorf("TrackMatchesQuery(field=%v q=%q) = %v, want %v", c.field, c.q, got, c.want)
		}
	}
}
