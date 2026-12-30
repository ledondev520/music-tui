package tui

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

// legacyLosslessFirst is the reference implementation with a full keep slice.
func legacyLosslessFirst(tracks []library.Track, idxs []int) []int {
	type entry struct {
		pos     int
		quality int
	}
	best := make(map[string]entry, len(idxs))
	for _, i := range idxs {
		t := &tracks[i]
		key := formatDedupKey(t)
		q := library.QualityOf(t.Format())
		if prev, ok := best[key]; !ok || q > prev.quality {
			best[key] = entry{pos: i, quality: q}
		}
	}
	keep := make([]bool, len(tracks))
	for _, e := range best {
		keep[e.pos] = true
	}
	out := make([]int, 0, len(best))
	for _, i := range idxs {
		if keep[i] {
			out = append(out, i)
		}
	}
	return out
}

func TestLosslessFirstIndicesMatchLegacy(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	formats := []string{"MP3", "FLAC", "WAV", "OGG", "M4A"}
	artists := []string{"Alpha", "ALPHA", "Beta", "Ünïcode", "ünïcode", ""}
	titles := []string{"One", "one", "Two", "Ünïcode", "ünïcode"}
	albums := []string{"X", "x", "Y"}
	tracks := make([]library.Track, 200)
	for i := range tracks {
		tracks[i] = library.Track{
			ID:         fmt.Sprintf("t%d", i),
			Title:      titles[rng.Intn(len(titles))],
			Artist:     artists[rng.Intn(len(artists))],
			Album:      albums[rng.Intn(len(albums))],
			FileFormat: formats[rng.Intn(len(formats))],
		}
	}
	for trial := 0; trial < 50; trial++ {
		idxs := make([]int, 0, len(tracks)/2)
		for i := range tracks {
			if rng.Intn(2) == 0 {
				idxs = append(idxs, i)
			}
		}
		got := applyFormatPreferenceIndices(tracks, idxs, formatPrefLosslessFirst)
		want := legacyLosslessFirst(tracks, idxs)
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Fatalf("trial %d mismatch:\n got  %v\n want %v", trial, got, want)
		}
	}
}

func TestLosslessFirstIndicesEmptyAndSingle(t *testing.T) {
	tracks := []library.Track{{Title: "A", FileFormat: "MP3"}}
	if got := applyFormatPreferenceIndices(tracks, nil, formatPrefLosslessFirst); len(got) != 0 {
		t.Fatalf("nil idxs = %v, want empty", got)
	}
	if got := applyFormatPreferenceIndices(tracks, []int{0}, formatPrefLosslessFirst); len(got) != 1 || got[0] != 0 {
		t.Fatalf("single idx = %v, want [0]", got)
	}
}
