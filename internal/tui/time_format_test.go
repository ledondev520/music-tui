package tui

import (
	"fmt"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
)

func TestFormatTimePairMatchesSprintf(t *testing.T) {
	positions := []time.Duration{-5 * time.Second, 0, 59 * time.Second, 61 * time.Second, 5*time.Minute + 30*time.Second, 100*time.Minute + 7*time.Second}
	durs := []time.Duration{-1, 0, 9 * time.Second, 10 * time.Second, 9*time.Minute + 45*time.Second, 100*time.Hour + time.Minute}
	for _, pos := range positions {
		for _, dur := range durs {
			want := fmt.Sprintf("%s / %s", formatDuration(pos), formatDuration(dur))
			if got := formatTimePair(pos, dur); got != want {
				t.Errorf("formatTimePair(%v,%v) = %q, want %q", pos, dur, got, want)
			}
		}
	}
}

func TestFormatVolumePercentMatchesSprintf(t *testing.T) {
	vols := []float64{-1, 0, 0.004, 0.005, 0.12, 0.5, 0.999, 1.0, 1.0001, 1.5}
	for _, v := range vols {
		want := fmt.Sprintf("%d%%", volumePercent(v))
		if v > 1.0 {
			want = "100%+"
		}
		if got := formatVolumePercent(v); got != want {
			t.Errorf("formatVolumePercent(%v) = %q, want %q", v, got, want)
		}
	}
}

func TestTrackRightColTextMatchesBuilder(t *testing.T) {
	tracks := []library.Track{
		{Path: "/a.flac", FileFormat: "FLAC", Duration: 5*time.Minute + 30*time.Second},
		{Path: "/b.ogg", FileFormat: "OGG", Duration: 0},
		{Path: "/c.mp3", FileFormat: "MP3", Duration: -time.Second},
		{Path: "/d.wav", FileFormat: "WAV", Duration: 100*time.Minute + 59*time.Second},
	}
	for _, tr := range tracks {
		want := tr.Format() + " " + formatDuration(tr.Duration)
		if got := trackRightColText(&tr); got != want {
			t.Errorf("trackRightColText(%v) = %q, want %q", tr.Path, got, want)
		}
	}
}
