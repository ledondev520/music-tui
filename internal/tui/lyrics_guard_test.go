package tui

import (
	"context"
	"testing"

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
