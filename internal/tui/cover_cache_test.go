package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/lyrics"
)

func TestGetCoverArtRendersAndCachesEmbeddedArt(t *testing.T) {
	a := testApp()
	art := testImageBytes(t, 8, 8, "png")
	a.currentTrack = &library.Track{ID: "t1", Path: "/m/a.mp3", CoverArt: art}

	first := a.getCoverArt(20, 10)
	if first == "" || !strings.Contains(first, "▀") {
		t.Fatal("getCoverArt did not render embedded cover art")
	}
	if a.coverPlaceholder {
		t.Fatal("rendered art wrongly marked as placeholder")
	}
	if a.coverW != 20 {
		t.Fatalf("coverW = %d, want 20", a.coverW)
	}
	second := a.getCoverArt(20, 10)
	if second != first {
		t.Fatal("getCoverArt did not reuse the cached render for the same size")
	}

	// A different size forces a re-render.
	third := a.getCoverArt(30, 15)
	if third == first {
		t.Fatal("getCoverArt reused the cache across different sizes")
	}
}

func TestGetCoverArtLazyLoadsCoverPath(t *testing.T) {
	dir := t.TempDir()
	coverPath := filepath.Join(dir, "cover.png")
	if err := os.WriteFile(coverPath, testImageBytes(t, 8, 8, "png"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := testApp()
	a.currentTrack = &library.Track{ID: "t1", Path: "/m/a.mp3", CoverPath: coverPath}

	out := a.getCoverArt(20, 10)
	if out == "" || !strings.Contains(out, "▀") {
		t.Fatal("getCoverArt did not load cover from CoverPath")
	}
	if len(a.currentTrack.CoverArt) == 0 {
		t.Fatal("CoverArt was not cached back into the track after lazy load")
	}
}

func TestGetCoverArtFallsBackToPlaceholderOnBadData(t *testing.T) {
	a := testApp()
	a.currentTrack = &library.Track{ID: "t1", Path: "/m/a.mp3", CoverArt: []byte("not an image")}
	out := a.getCoverArt(20, 10)
	if out == "" {
		t.Fatal("getCoverArt returned empty for bad data")
	}
	if !a.coverPlaceholder {
		t.Fatal("bad cover data did not fall back to placeholder")
	}

	// Missing CoverPath also falls back to placeholder.
	b := testApp()
	b.currentTrack = &library.Track{ID: "t2", Path: "/m/b.mp3", CoverPath: filepath.Join(t.TempDir(), "missing.png")}
	if out := b.getCoverArt(20, 10); out == "" || !b.coverPlaceholder {
		t.Fatal("missing CoverPath did not fall back to placeholder")
	}
}

func TestCoverPlaceholderHonorsIconSet(t *testing.T) {
	oldIcons := ActiveIconSet()
	t.Cleanup(func() { setIconSet(oldIcons) })

	cases := []struct {
		set  iconSet
		icon string
	}{
		{iconSetNerdFont, "\U000f0384"},
		{iconSetEmoji, "♪"},
		{iconSetPlain, "#"},
	}
	for _, tc := range cases {
		setIconSet(tc.set)
		out := buildCoverPlaceholderSized(20, 10)
		if !strings.Contains(out, tc.icon) {
			t.Errorf("icon set %v: placeholder missing %q: %q", tc.set, tc.icon, out)
		}
	}
}

func TestIconSetToggleInvalidatesCoverPlaceholderCache(t *testing.T) {
	restoreLangIcons(t)
	setIconSet(iconSetNerdFont)
	a, _ := newSettingsTestApp(t)
	a.settingsActive = settingsFieldIconSet
	a.activeOvl = overlaySettings
	if out := a.getCoverArt(20, 10); !strings.Contains(out, "\U000f0384") {
		t.Fatalf("initial placeholder missing nerd glyph: %q", out)
	}
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if ActiveIconSet() == iconSetNerdFont {
		t.Fatal("icon set did not advance")
	}
	if a.coverRendered != "" {
		t.Fatal("icon set toggle did not invalidate cached cover render")
	}
	if out := a.getCoverArt(20, 10); !strings.Contains(out, iconCoverPlaceholder()) {
		t.Fatalf("placeholder did not re-render with new icon: %q", out)
	}
}

func TestBuildLyricsProviderChain(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	p := buildLyricsProvider()
	chain, ok := p.(*lyrics.ChainProvider)
	if !ok {
		t.Fatalf("buildLyricsProvider returned %T, want *lyrics.ChainProvider", p)
	}
	if len(chain.Providers) != 2 {
		t.Fatalf("chain providers = %d, want 2", len(chain.Providers))
	}
	if _, ok := chain.Providers[0].(lyrics.LocalLRCProvider); !ok {
		t.Fatalf("first provider = %T, want LocalLRCProvider", chain.Providers[0])
	}
	if _, ok := chain.Providers[1].(*lyrics.CachedProvider); !ok {
		t.Fatalf("second provider = %T, want *lyrics.CachedProvider", chain.Providers[1])
	}
}
