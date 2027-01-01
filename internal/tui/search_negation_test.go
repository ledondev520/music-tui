package tui

import (
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

func TestSelectTrackIndicesNegation(t *testing.T) {
	tracks := []library.Track{
		{ID: "1", Title: "Blue (Live)", Artist: "Miles Davis", Album: "Kind", FileFormat: "MP3"},
		{ID: "2", Title: "Blue in Green", Artist: "Miles Davis", Album: "Kind", FileFormat: "FLAC"},
		{ID: "3", Title: "So What", Artist: "Miles Davis", Album: "Kind", FileFormat: "FLAC"},
	}
	ids := func(raw string) []string {
		idx := selectTrackIndices(tracks, raw, formatPrefAll)
		out := make([]string, len(idx))
		for i, p := range idx {
			out[i] = tracks[p].ID
		}
		return out
	}
	if got := ids("miles -live"); len(got) != 2 || got[0] != "2" || got[1] != "3" {
		t.Fatalf("miles -live = %v, want [2 3]", got)
	}
	if got := ids("-f:flac"); len(got) != 1 || got[0] != "1" {
		t.Fatalf("-f:flac = %v, want [1]", got)
	}
	if got := ids("blue -a:kind"); len(got) != 0 {
		t.Fatalf("blue -a:kind = %v, want none", got)
	}
	if got := ids("-zzz"); len(got) != 3 {
		t.Fatalf("-zzz = %v, want all", got)
	}
}
