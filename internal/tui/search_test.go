package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

func TestContainsFoldMatchesLowerContains(t *testing.T) {
	cases := []struct{ s, q string }{
		{"Hello World", "hello"},
		{"Hello World", "WORLD"},
		{"Hello", "xyz"},
		{"Hello", ""},
		{"ABCabc", "ca"},
		{"中文标题", "中文"},
		{"中文标题", "标题"},
		{"中文Title", "title"},
		{"Mixed 中文 AND cap", "and"},
		{"a", "aa"},
		{"", "a"},
		{"Straße", "STRASSE"},
		{"ÉCOLE", "école"},
	}
	for _, tc := range cases {
		want := strings.Contains(strings.ToLower(tc.s), strings.ToLower(tc.q))
		if got := containsFold(tc.s, strings.ToLower(tc.q)); got != want {
			t.Errorf("containsFold(%q,%q)=%v want %v", tc.s, tc.q, got, want)
		}
	}
}

func TestTrackMatchesQueryEquivalent(t *testing.T) {
	dir := t.TempDir()
	noTitlePath := filepath.Join(dir, "Song Name.mp3")
	if err := os.WriteFile(noTitlePath, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	tracks := []library.Track{
		{Title: "Blue Sky", Artist: "Adele", Album: "21", FileFormat: "MP3"},
		{Title: "", Artist: "", Album: "混音合集", Path: noTitlePath, FileFormat: "FLAC"},
		{Title: "Canción", Artist: "Édith", Album: "Été", FileFormat: "OGG"},
	}
	queries := []string{"blue", "BLUE", "a:21", "s:adele", "t:sky", "f:flac", "混音", "é", "song name", ""}
	for _, q := range queries {
		field, term := parseSearchQuery(q)
		for _, tr := range tracks {
			got := trackMatchesQuery(tr, field, term)
			var want bool
			switch field {
			case searchFieldArtist:
				want = strings.Contains(strings.ToLower(tr.Artist), term) ||
					strings.Contains(strings.ToLower(tr.AlbumArtist), term)
			case searchFieldAlbum:
				want = strings.Contains(strings.ToLower(tr.Album), term)
			case searchFieldTitle:
				want = strings.Contains(strings.ToLower(tr.DisplayTitle()), term)
			case searchFieldFormat:
				want = strings.Contains(strings.ToLower(tr.Format()), term)
			default:
				want = term == "" ||
					strings.Contains(strings.ToLower(tr.DisplayTitle()), term) ||
					strings.Contains(strings.ToLower(tr.Artist), term) ||
					strings.Contains(strings.ToLower(tr.AlbumArtist), term) ||
					strings.Contains(strings.ToLower(tr.Album), term)
			}
			if got != want {
				t.Errorf("query %q track %q/%q: got %v want %v", q, tr.Title, tr.Artist, got, want)
			}
		}
	}
}

func TestContainsFoldAllocsASCII(t *testing.T) {
	if testing.Short() {
		return
	}
	allocs := testing.AllocsPerRun(100, func() {
		containsFold("Track 123 by Artist 4", "artist")
	})
	if allocs != 0 {
		t.Fatalf("containsFold allocated %v times on ASCII input, want 0", allocs)
	}
}
