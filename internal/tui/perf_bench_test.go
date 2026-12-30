package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/lyrics"
	"github.com/lonsty/music-tui/internal/store"
)

// benchTracks10K builds a deterministic 10k-track library with repeated
// album/artist structure so format-preference grouping stays realistic.
func benchTracks10K() []library.Track {
	tracks := make([]library.Track, 10000)
	for i := range tracks {
		format := "MP3"
		if i%3 == 0 {
			format = "FLAC"
		}
		tracks[i] = library.Track{
			ID:          fmt.Sprintf("id-%d", i),
			Path:        fmt.Sprintf("/music/%d/file-%d.mp3", i/10, i),
			Title:       fmt.Sprintf("Track %d", i),
			Artist:      fmt.Sprintf("Artist %d", i/20),
			AlbumArtist: fmt.Sprintf("Artist %d", i/20),
			Album:       fmt.Sprintf("Album %d", i/100),
			TrackNumber: fmt.Sprintf("%d", i%100+1),
			Year:        "2000",
			FileFormat:  format,
			Duration:    3 * time.Minute,
		}
	}
	return tracks
}

// benchApp10K builds a renderable App backed by the 10k-track library.
func benchApp10K(b *testing.B) *App {
	b.Helper()
	a := &App{
		musicDir:  "/music",
		W:         120,
		H:         40,
		activeTab: tabLocal,

		searchInput: textinput.New(),
		progressBar: progress.New(progress.WithoutPercentage()),

		mqTitle:  NewMarquee("", marqueeSep),
		mqMeta:   NewMarquee("", marqueeSep),
		mqArtist: NewMarquee("", marqueeSep),
		mqAlbum:  NewMarquee("", marqueeSep),
		mqRow:    NewMarquee("", marqueeSep),
		mqPlRow:  NewMarquee("", marqueeSep),

		PlaybackState: PlaybackState{volume: 0.8},
		LibraryState:  LibraryState{tracks: benchTracks10K(), formatPref: formatPrefAll},
		LyricsState:   LyricsState{activeIdx: -1, prevActiveIdx: -1, browseCenterIdx: -1},
	}
	a.applyFilter()
	a.cursorPos = 5000
	a.currentTrack = &a.tracks[0]
	a.syncMarquees()
	a.syncRowMarquee()
	return a
}

func BenchmarkApplyFilter10K(b *testing.B) {
	cases := []struct {
		name string
		set  func(*App)
	}{
		{"Empty", func(a *App) { a.searchInput.SetValue("") }},
		{"Prefix", func(a *App) { a.searchInput.SetValue("a:album 5") }},
		{"LosslessFirst", func(a *App) { a.formatPref = formatPrefLosslessFirst }},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			a := benchApp10K(b)
			tc.set(a)
			b.ResetTimer()
			for range b.N {
				a.applyFilter()
			}
		})
	}
}

func BenchmarkSelectTrackIndices10K(b *testing.B) {
	tracks := benchTracks10K()
	cases := []struct {
		name  string
		query string
		pref  formatPreference
	}{
		{"Empty", "", formatPrefAll},
		{"Title", "t:track 99", formatPrefAll},
		{"LosslessFirst", "artist 5", formatPrefLosslessFirst},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				_ = selectTrackIndices(tracks, tc.query, tc.pref)
			}
		})
	}
}

func BenchmarkViewNormal10K(b *testing.B) {
	a := benchApp10K(b)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		_ = a.View()
	}
}

func BenchmarkViewFullscreen10K(b *testing.B) {
	a := benchApp10K(b)
	a.currentView = viewFullscreen
	a.lines = make([]lyrics.Line, 300)
	for i := range a.lines {
		a.lines[i] = lyrics.Line{Time: time.Duration(i) * time.Second, Text: fmt.Sprintf("Lyric line %d", i)}
	}
	a.synced = true
	a.activeIdx = 150
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		_ = a.View()
	}
}

func BenchmarkRenderQueueOverlay200(b *testing.B) {
	a := benchApp10K(b)
	a.activeOvl = overlayQueue
	a.ids = make([]string, 200)
	for i := range a.ids {
		a.ids[i] = fmt.Sprintf("id-%d", i*37)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		_ = a.renderQueueOverlay()
	}
}

// BenchmarkRenderGroupList10K renders the album group list of a 10k-group
// library (one track per album).  Rendering should only pay for visible rows.
func BenchmarkRenderGroupList10K(b *testing.B) {
	tracks := benchTracks10K()
	for i := range tracks {
		tracks[i].Album = fmt.Sprintf("Album %d", i)
	}
	a := &App{
		musicDir:      "/music",
		W:             120,
		H:             40,
		activeTab:     tabLocal,
		searchInput:   textinput.New(),
		progressBar:   progress.New(progress.WithoutPercentage()),
		mqTitle:       NewMarquee("", marqueeSep),
		mqMeta:        NewMarquee("", marqueeSep),
		mqArtist:      NewMarquee("", marqueeSep),
		mqAlbum:       NewMarquee("", marqueeSep),
		mqRow:         NewMarquee("", marqueeSep),
		mqPlRow:       NewMarquee("", marqueeSep),
		PlaybackState: PlaybackState{volume: 0.8},
		LibraryState:  LibraryState{tracks: tracks, formatPref: formatPrefAll, view: libraryViewAlbums},
		LyricsState:   LyricsState{activeIdx: -1, prevActiveIdx: -1, browseCenterIdx: -1},
	}
	a.applyFilter()
	a.rebuildGroups()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		_ = a.renderGroupList(70, a.panelInnerH())
	}
}

// BenchmarkRenderAddToPlaylistOverlay measures rendering the add-to-playlist
// picker with a short and a very long playlist list.
func BenchmarkRenderAddToPlaylistOverlay(b *testing.B) {
	for _, n := range []int{10, 10000} {
		b.Run(fmt.Sprintf("playlists=%d", n), func(b *testing.B) {
			a := testApp()
			a.W, a.H = 100, 30
			a.activeOvl = overlayAddToPlaylist
			a.ovlPlaylists = make([]store.Playlist, n)
			for i := range a.ovlPlaylists {
				a.ovlPlaylists[i] = store.Playlist{ID: fmt.Sprintf("p%d", i), Name: fmt.Sprintf("Playlist %d", i)}
			}
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				_ = a.renderAddToPlaylistOverlay()
			}
		})
	}
}

// BenchmarkRenderAddTracksPanel renders the inline add-tracks panel for a 10k
// library with a short and a full-size playlist.
func BenchmarkRenderAddTracksPanel(b *testing.B) {
	for _, plN := range []int{10, 10000} {
		b.Run(fmt.Sprintf("playlist=%d", plN), func(b *testing.B) {
			tracks := benchTracks10K()
			a := &App{
				musicDir:      "/music",
				W:             120,
				H:             40,
				activeTab:     tabLocal,
				searchInput:   textinput.New(),
				progressBar:   progress.New(progress.WithoutPercentage()),
				mqTitle:       NewMarquee("", marqueeSep),
				mqMeta:        NewMarquee("", marqueeSep),
				mqArtist:      NewMarquee("", marqueeSep),
				mqAlbum:       NewMarquee("", marqueeSep),
				mqRow:         NewMarquee("", marqueeSep),
				mqPlRow:       NewMarquee("", marqueeSep),
				OverlayState:  OverlayState{addInput: textinput.New()},
				PlaybackState: PlaybackState{volume: 0.8},
				LibraryState:  LibraryState{tracks: tracks, formatPref: formatPrefAll},
				LyricsState:   LyricsState{activeIdx: -1, prevActiveIdx: -1, browseCenterIdx: -1},
			}
			a.applyFilter()
			a.addingTracks = true
			a.addDelta = map[string]int{}
			a.addResults = selectTrackIndices(a.tracks, "", a.formatPref)
			a.plTracks = tracks[:plN]
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				_ = a.renderPlaylistAddPanel(70, a.panelInnerH())
			}
		})
	}
}

func BenchmarkUpdateKey10K(b *testing.B) {
	a := benchApp10K(b)
	msg := tea.KeyMsg{Type: tea.KeyDown}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		a.Update(msg)
	}
}

func BenchmarkApplyFilterDrilldown10K(b *testing.B) {
	a := benchApp10K(b)
	ids := make(map[string]bool, 1000)
	for i := range 1000 {
		ids[fmt.Sprintf("id-%d", i*10)] = true
	}
	a.drilldown = &groupRef{kind: libraryViewAlbums, key: "k", ids: ids}
	for _, q := range []string{"", "track 9"} {
		b.Run("q="+q, func(b *testing.B) {
			a.searchInput.SetValue(q)
			b.ResetTimer()
			for range b.N {
				a.applyFilter()
			}
		})
	}
}

// BenchmarkClipToWidth measures the header row clip path for rows that fit
// (the common case) and rows that overflow.
func BenchmarkClipToWidth(b *testing.B) {
	fit := "\x1b[1;38;2;205;214;244mLibrary\x1b[0m\x1b[38;2;108;112;134m  1/10000 tracks\x1b[0m"
	over := strings.Repeat("x", 200)
	b.Run("fit", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			_ = clipToWidth(fit, 70)
		}
	})
	b.Run("overflow", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			_ = clipToWidth(over, 70)
		}
	})
}

// BenchmarkRenderSettingsOverlay measures a full settings overlay frame.
func BenchmarkRenderSettingsOverlay(b *testing.B) {
	a := benchApp10K(b)
	a.activeOvl = overlaySettings
	a.settingsInput = textinput.New()
	a.settingsInput.SetValue("/music")
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		_ = a.renderSettingsOverlay()
	}
}

// BenchmarkRenderPlaylistListLevel measures rendering the playlist list panel
// with a full visible window of playlists.
func BenchmarkRenderPlaylistListLevel(b *testing.B) {
	a := testApp()
	a.W, a.H = 100, 30
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.playlists = make([]store.Playlist, 40)
	for i := range a.playlists {
		id := fmt.Sprintf("p%d", i)
		if i == 0 {
			id = store.FavoritesPlaylistID
		}
		a.playlists[i] = store.Playlist{ID: id, Name: fmt.Sprintf("Playlist %d", i), TrackCount: i * 37}
	}
	a.mqPlRow = NewMarquee("", marqueeSep)
	innerW, innerH := a.trackListInnerW(), a.panelInnerH()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		_ = a.renderPlaylistListLevel(innerW, innerH)
	}
}
