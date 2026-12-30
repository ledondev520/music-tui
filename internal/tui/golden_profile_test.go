package tui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// TestGoldenRenderColourProfiles locks the rendered frames for the styled
// colour profiles. The default goldens run under the Ascii profile and contain
// no escape sequences, so these snapshots are the byte-level guard for
// TrueColor/ANSI256/ANSI output (direct SGR writers, quantisation and border
// fallback).
func TestGoldenRenderColourProfiles(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })

	profiles := []struct {
		slug string
		prof termenv.Profile
	}{
		{"truecolor", termenv.TrueColor},
		{"ansi256", termenv.ANSI256},
		{"ansi", termenv.ANSI},
	}

	dir := filepath.Join("testdata", "golden", "profile")
	if *updateGolden {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	for _, prof := range profiles {
		for _, tc := range goldenCases {
			t.Run(prof.slug+"/"+tc.name, func(t *testing.T) {
				lipgloss.SetColorProfile(prof.prof)
				a := newGoldenApp(t)
				tc.prep(a)
				// Rendering twice must be stable; the second call is what the
				// snapshot captures, so first-frame-only state shows up here.
				_ = a.View()
				got := a.View()

				path := filepath.Join(dir, prof.slug+"-"+tc.name+".golden")
				if *updateGolden {
					if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
						t.Fatal(err)
					}
					return
				}
				want, err := os.ReadFile(path)
				if err != nil {
					t.Fatalf("read golden (run with -update-golden): %v", err)
				}
				if got != string(want) {
					t.Fatalf("render mismatch for %s/%s\n--- want ---\n%q\n--- got ---\n%q", prof.slug, tc.name, want, got)
				}
			})
		}
	}
}
