package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// legacyMeasurePanelLines is the pre-layout scanner, kept as the reference
// implementation for equivalence tests.
func legacyMeasurePanelLines(content string, innerW int) ([]int, bool) {
	var widths []int
	lineW := 0
	styleActive := false
	for i := 0; i < len(content); {
		b := content[i]
		switch {
		case b == '\n':
			if styleActive || lineW > innerW {
				return nil, false
			}
			widths = append(widths, lineW)
			lineW = 0
			styleActive = false
			i++
		case b == 0x1b:
			if i+1 >= len(content) || content[i+1] != '[' {
				return nil, false
			}
			j := i + 2
			for j < len(content) && (content[j] < 0x40 || content[j] > 0x7e) {
				j++
			}
			if j >= len(content) || content[j] != 'm' {
				return nil, false
			}
			styleActive = sgrLeavesStyle(content[i+2 : j])
			i = j + 1
		case b >= 0x20 && b < 0x7f:
			start := i
			for i < len(content) && content[i] >= 0x20 && content[i] < 0x7f {
				i++
			}
			lineW += i - start
		case b >= 0x80:
			start := i
			for i < len(content) && content[i] >= 0x80 {
				i++
			}
			lineW += strWidth(content[start:i])
		default:
			return nil, false
		}
	}
	if styleActive || lineW > innerW {
		return nil, false
	}
	widths = append(widths, lineW)
	return widths, true
}

func panelLayoutCorpus() []string {
	emptyLines := strings.Repeat("\n", 200) // exceeds the 128-line stack buffers
	tall := strings.Repeat("row\n", 300)
	return []string{
		"",
		"abc",
		"a\n\nbbbb",
		"\nleading newline",
		"trailing newline\n",
		"中文标题\n短",
		"🎉🎉 emoji\n中文 · mix",
		"\x1b[1;38;2;1;2;3mstyled\x1b[0m plain",
		"\x1b[38;5;208m256 color\x1b[0m",
		"\x1b[1mopen at end",
		"\x1b[1mopen\nreset next line",
		"\x1b[1mab\x1b[0mcd",
		"a\tb",
		"a\rb",
		"\x07bell",
		"\x1b]0;title\x07",
		"\x1b[2J",
		strings.Repeat("x", 40),
		"中文中文中文中文中文中文中文中文中文中文中文中文",
		emptyLines,
		tall,
	}
}

func TestPanelLineLayoutMatchesLegacyMeasure(t *testing.T) {
	corpus := panelLayoutCorpus()
	for _, c := range corpus {
		for _, innerW := range []int{0, 1, 5, 10, 20, 80} {
			want, wantOK := legacyMeasurePanelLines(c, innerW)
			var lb panelLayoutBuf
			got := layoutPanelLines(c, innerW, &lb)
			if got.ok != wantOK {
				t.Fatalf("innerW=%d content=%q: ok = %v, want %v", innerW, c, got.ok, wantOK)
				continue
			}
			if !wantOK {
				continue
			}
			if len(got.widths) != len(want) || len(got.starts) != len(want) || len(got.ends) != len(want) {
				t.Fatalf("innerW=%d content=%q: lines = %d/%d/%d, want %d", innerW, c, len(got.widths), len(got.starts), len(got.ends), len(want))
			}
			for i, w := range want {
				if got.widths[i] != w {
					t.Fatalf("innerW=%d line %d: width = %d, want %d", innerW, i, got.widths[i], w)
				}
				// The recorded span must be the exact line text without the newline.
				lines := strings.Split(c, "\n")
				if got.starts[i] > got.ends[i] || got.ends[i] > len(c) {
					t.Fatalf("innerW=%d line %d: bad span %d..%d", innerW, i, got.starts[i], got.ends[i])
				}
				if span := c[got.starts[i]:got.ends[i]]; span != lines[i] {
					t.Fatalf("innerW=%d line %d: span = %q, want %q", innerW, i, span, lines[i])
				}
			}
			// Already-measured widths are returned verbatim by measurePanelLinesInto.
			if out, ok := measurePanelLinesInto(c, innerW, nil); !ok || len(out) != len(want) {
				t.Fatalf("measurePanelLinesInto mismatch for innerW=%d content=%q", innerW, c)
			}
			// The packed width sum is the widest line.
			widest := 0
			for _, w := range want {
				if w > widest {
					widest = w
				}
			}
			if got.widest != widest {
				t.Fatalf("widest = %d, want %d", got.widest, widest)
			}
		}
	}
}

func TestPanelRenderersMatchLegacyAcrossProfiles(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	corpus := append(panelLayoutCorpus(),
		"\x1b[1;38;2;255;0;0mred bold\x1b[0m\n\x1b[3mitalic\x1b[0m",
		"\x1b[48;5;236m bg \x1b[0m",
	)
	for _, prof := range []termenv.Profile{termenv.Ascii, termenv.ANSI, termenv.ANSI256, termenv.TrueColor} {
		lipgloss.SetColorProfile(prof)
		for _, c := range corpus {
			for _, dims := range [][2]int{{10, 3}, {20, 5}, {40, 1}, {1, 2}, {80, 40}} {
				w, h := dims[0], dims[1]
				// Plain border: direct path must equal the style renderer.
				want := stylePanelBorder.Width(w).Height(h).Render(c)
				if got := renderPanelBorderBlock(c, w, h); got.text != want {
					t.Fatalf("profile=%s border %dx%d content=%q mismatch", prof.Name(), w, h, c)
				}
				// Fused centred border: when valid, equals centerBlock + border.
				got := renderCenteredPanelBorder(c, w, h)
				_, valid := legacyMeasurePanelLines(c, w)
				if got.ok != valid {
					t.Fatalf("profile=%s centered %dx%d ok = %v, want %v for %q", prof.Name(), w, h, got.ok, valid, c)
				}
				if got.ok {
					wantC := renderPanelBorder(centerBlock(c, w, h), w, h)
					if got.text != wantC {
						t.Fatalf("profile=%s centered %dx%d mismatch\n got %q\nwant %q", prof.Name(), w, h, got.text, wantC)
					}
					if got.width != w+2 {
						t.Fatalf("profile=%s centered width = %d, want %d", prof.Name(), got.width, w+2)
					}
				}
			}
		}
	}
}
