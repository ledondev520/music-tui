package tui

import (
	"context"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/textinput"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/lyrics"
)

type guardProvider struct {
	lines []lyrics.Line
}

func (g *guardProvider) Fetch(_ context.Context, _ library.Track) ([]lyrics.Line, error) {
	return g.lines, nil
}

func TestPlayResultMsgWithNilLyricsDeps(t *testing.T) {
	a := &App{
		searchInput: textinput.New(),
		mqRow:       NewMarquee("", marqueeSep),
		mqTitle:     NewMarquee("", marqueeSep),
		mqMeta:      NewMarquee("", marqueeSep),
		mqArtist:    NewMarquee("", marqueeSep),
		mqAlbum:     NewMarquee("", marqueeSep),
		mqPlRow:     NewMarquee("", marqueeSep),
		LibraryState: LibraryState{
			tracks: []library.Track{{ID: "t1", Path: "/music/a.mp3", Title: "A"}},
		},
	}
	a.applyFilter()
	track := a.tracks[0]

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("playResultMsg panicked with nil provider/netCancel: %v", r)
		}
	}()
	a.Update(playResultMsg{track: &track})
	if a.currentTrack == nil || a.currentTrack.ID != "t1" {
		t.Fatalf("currentTrack = %v, want t1", a.currentTrack)
	}
	if a.lyricsLoading {
		t.Fatal("lyricsLoading should be false when provider is nil")
	}
	if cmd := a.cmdLoadLyrics(track); cmd != nil {
		t.Fatal("cmdLoadLyrics should return nil when provider is nil")
	}
}

func TestPlayResultMsgWithProviderSetsLoading(t *testing.T) {
	a := &App{
		searchInput:  textinput.New(),
		mqRow:        NewMarquee("", marqueeSep),
		mqTitle:      NewMarquee("", marqueeSep),
		mqMeta:       NewMarquee("", marqueeSep),
		mqArtist:     NewMarquee("", marqueeSep),
		mqAlbum:      NewMarquee("", marqueeSep),
		mqPlRow:      NewMarquee("", marqueeSep),
		netCancel:    func() {},
		LibraryState: LibraryState{tracks: []library.Track{{ID: "t1", Path: "/music/a.mp3", Title: "A"}}},
		LyricsState:  LyricsState{provider: &guardProvider{lines: []lyrics.Line{{Text: "hello"}}}},
	}
	a.applyFilter()
	track := a.tracks[0]
	a.Update(playResultMsg{track: &track})
	if !a.lyricsLoading {
		t.Fatal("lyricsLoading should be true while provider fetch is pending")
	}
	if a.netCancel == nil {
		t.Fatal("netCancel not installed")
	}
}

func TestStaleLyricsResultsIgnored(t *testing.T) {
	a := updateApp(t)
	a.provider = &guardProvider{}
	tr := a.tracks[0]
	a.currentTrack = &tr

	// Start a request on the current generation.
	a.lyricsLoading = true
	gen := a.lyricsGen
	if cmd := a.cmdLoadLyrics(tr); cmd == nil {
		t.Fatal("cmdLoadLyrics returned nil")
	}
	// Simulate replaying the same track: reset bumps the generation.
	a.clearLyricsState()
	a.lyricsLoading = true
	// A stale cancelled error from the old request must not clear lyrics or
	// finish the new request's loading state.
	a.Update(lyricsLoadedMsg{
		gen:     gen,
		trackID: tr.ID,
		lines:   []lyrics.Line{{Time: time.Second, Text: "one"}},
	})
	a.Update(lyricsLoadedMsg{gen: gen, trackID: tr.ID, err: context.Canceled})
	if !a.lyricsLoading {
		t.Fatal("stale lyrics response cleared loading state")
	}
	if a.lines != nil {
		t.Fatalf("stale lyrics response populated lines: %v", a.lines)
	}

	// The current generation response applies normally and ends loading.
	a.Update(lyricsLoadedMsg{
		gen:     a.lyricsGen,
		trackID: tr.ID,
		lines:   []lyrics.Line{{Time: time.Second, Text: "fresh"}},
	})
	if a.lyricsLoading {
		t.Fatal("current lyrics response did not clear loading")
	}
	if len(a.lines) != 1 || a.lines[0].Text != "fresh" {
		t.Fatalf("lines = %v, want fresh", a.lines)
	}

	// Stop/reset cancels the in-flight request.
	canceled := false
	a.netCancel = func() { canceled = true }
	a.clearLyricsState()
	if !canceled {
		t.Fatal("clearLyricsState did not cancel the in-flight lyrics request")
	}
	if a.netCancel != nil {
		t.Fatal("netCancel not cleared after cancellation")
	}
	// Late response from before the reset is ignored.
	a.lyricsLoading = true
	a.Update(lyricsLoadedMsg{gen: a.lyricsGen - 1, trackID: tr.ID, err: context.Canceled})
	if !a.lyricsLoading {
		t.Fatal("response from cancelled generation ended loading")
	}
}
