package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestWriteProgressBarMatchesBubblesTrueColor(t *testing.T) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })

	for _, width := range []int{1, 2, 4, 10, 37} {
		for _, pct := range []float64{-0.2, 0, 0.25, 0.5, 1, 1.4} {
			m := progress.New(
				progress.WithGradient("#89B4FA", "#CBA6F7"),
				progress.WithoutPercentage(),
				progress.WithColorProfile(termenv.TrueColor),
			)
			m.Width = width
			want := m.ViewAs(pct)
			var sb strings.Builder
			if !writeProgressBar(&sb, width, pct) {
				t.Fatalf("writeProgressBar returned false in TrueColor")
			}
			if got := sb.String(); got != want {
				t.Fatalf("width=%d pct=%v:\n got %q\nwant %q", width, pct, got, want)
			}
		}
	}
}

func TestWriteProgressBarFallsBackOutsideTrueColor(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	for _, prof := range []termenv.Profile{termenv.ANSI256, termenv.ANSI} {
		lipgloss.SetColorProfile(prof)
		var sb strings.Builder
		if writeProgressBar(&sb, 10, 0.5) {
			t.Errorf("%s: writeProgressBar should defer to the model renderer", prof.Name())
		}
	}
}

func TestWriteProgressBarMatchesBubblesAscii(t *testing.T) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.Ascii)
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })

	for _, width := range []int{1, 2, 4, 10, 37} {
		for _, pct := range []float64{-0.2, 0, 0.25, 0.5, 1, 1.4} {
			m := progress.New(
				progress.WithGradient("#89B4FA", "#CBA6F7"),
				progress.WithoutPercentage(),
				progress.WithColorProfile(termenv.Ascii),
			)
			m.Width = width
			want := m.ViewAs(pct)
			var sb strings.Builder
			if !writeProgressBar(&sb, width, pct) {
				t.Fatalf("writeProgressBar returned false in Ascii")
			}
			if got := sb.String(); got != want {
				t.Fatalf("width=%d pct=%v:\n got %q\nwant %q", width, pct, got, want)
			}
		}
	}
}

func TestProgressBarLineMatchesViewAsAscii(t *testing.T) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.Ascii)
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })

	a := &App{progressBar: progress.New(
		progress.WithGradient("#89B4FA", "#CBA6F7"),
		progress.WithoutPercentage(),
		progress.WithColorProfile(termenv.Ascii),
	)}
	for _, width := range []int{4, 20} {
		for _, pct := range []float64{0, 0.33, 1} {
			m := a.progressBar
			m.Width = width
			if got, want := a.progressBarLine(width, pct), m.ViewAs(pct); got != want {
				t.Fatalf("width=%d pct=%v: got %q want %q", width, pct, got, want)
			}
		}
	}
}

func TestProgressBarLineMatchesViewAsTrueColor(t *testing.T) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })

	a := &App{progressBar: progress.New(
		progress.WithGradient("#89B4FA", "#CBA6F7"),
		progress.WithoutPercentage(),
	)}
	for _, width := range []int{4, 20} {
		for _, pct := range []float64{0, 0.33, 1} {
			m := a.progressBar
			m.Width = width
			if got, want := a.progressBarLine(width, pct), m.ViewAs(pct); got != want {
				t.Fatalf("width=%d pct=%v: got %q want %q", width, pct, got, want)
			}
		}
	}
	a.progressFast = 0
	// A custom solid-fill model must not take the gradient fast path.
	a.progressBar = progress.New(progress.WithSolidFill("#ff0000"), progress.WithoutPercentage())
	m := a.progressBar
	m.Width = 10
	if got, want := a.progressBarLine(10, 0.5), m.ViewAs(0.5); got != want {
		t.Fatalf("solid fill fallback mismatch: got %q want %q", got, want)
	}
}

func TestWriteCenteredProgressBarMatchesCenterLines(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.Ascii, termenv.ANSI256} {
		lipgloss.SetColorProfile(prof)
		for _, outerW := range []int{1, 10, 34, 60} {
			for _, barW := range []int{0, 4, outerW - 2, outerW, outerW + 3} {
				for _, pct := range []float64{0, 0.2, 0.5, 1} {
					a := &App{progressBar: progress.New(
						progress.WithGradient("#89B4FA", "#CBA6F7"),
						progress.WithoutPercentage(),
						progress.WithColorProfile(prof),
					)}
					a.progressBar.Width = barW
					var sb strings.Builder
					a.writeCenteredProgressBar(&sb, barW, outerW, pct)
					a.progressBar.Width = barW
					want := centerLines(a.progressBarLine(barW, pct), outerW, "", false)
					if got := sb.String(); got != want {
						t.Fatalf("%s outerW=%d barW=%d pct=%v: got %q want %q", prof.Name(), outerW, barW, pct, got, want)
					}
				}
			}
		}
	}
}
