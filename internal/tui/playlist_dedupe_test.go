package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func playlistDedupeApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	st := openActionTestStore(t)
	tracks := []library.Track{
		{ID: "a-mp3", Path: "/m/a.mp3", Title: "Alpha", Artist: "X", Album: "A", FileFormat: "MP3"},
		{ID: "b", Path: "/m/b.mp3", Title: "Beta", Artist: "Y", Album: "A", FileFormat: "MP3"},
		{ID: "a-flac", Path: "/m/a.flac", Title: "Alpha", Artist: "x", Album: "a", FileFormat: "FLAC"},
		{ID: "c", Path: "/m/c.mp3", Title: "Gamma", Artist: "Z", Album: "A", FileFormat: "MP3"},
	}
	for i, tr := range tracks {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	for i, tr := range tracks {
		if err := st.AddTrackToPlaylist(pl.ID, tr.ID, i); err != nil {
			t.Fatal(err)
		}
	}
	a := testApp(tracks...)
	a.st = st
	a.W, a.H = 100, 30
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	a.playlists = []store.Playlist{{ID: store.FavoritesPlaylistID, Name: "Favorites"}, pl}
	a.plTracks = append([]library.Track(nil), tracks...)
	a.listCursor = 1
	return a, st
}

func TestPlaylistDedupeKeepsBestCopyAndUndoRestores(t *testing.T) {
	a, _ := playlistDedupeApp(t)
	a.trackCursor = 1
	cmd := a.handlePlaylistTracksKey(runeMsg("D"))
	if cmd == nil {
		t.Fatal("D returned nil command")
	}
	// a-mp3 is dropped because a-flac has higher quality; order stays a-flac,b,c.
	if got := playlistIDs(a.plTracks); got != "b,a-flac,c" {
		t.Fatalf("deduped = %s, want b,a-flac,c", got)
	}
	if a.trackCursor != 0 {
		t.Fatalf("cursor after dedupe = %d, want 0 (b)", a.trackCursor)
	}
	if !strings.Contains(a.statusMsg, "1") || !strings.Contains(a.statusMsg, "Road") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	if a.undoRemove == nil || a.undoRemove.kind != undoKindOrder {
		t.Fatalf("undo snapshot = %+v", a.undoRemove)
	}
	a.handlePlaylistTracksKey(runeMsg("u"))
	if got := playlistIDs(a.plTracks); got != "a-mp3,b,a-flac,c" {
		t.Fatalf("restored = %s", got)
	}
	if a.trackCursor != 1 {
		t.Fatalf("cursor after undo = %d, want 1", a.trackCursor)
	}
}

func TestPlaylistDedupeNoopWithoutDuplicates(t *testing.T) {
	a, _ := playlistDedupeApp(t)
	a.plTracks = a.plTracks[1:] // b, a-flac, c -> all unique
	a.trackCursor = 0
	a.statusMsg = ""
	a.undoRemove = nil
	a.handlePlaylistTracksKey(runeMsg("D"))
	if got := playlistIDs(a.plTracks); got != "b,a-flac,c" || a.statusMsg != "" || a.undoRemove != nil {
		t.Fatalf("noop changed state: %s %q %+v", got, a.statusMsg, a.undoRemove)
	}
	b, _ := playlistDedupeApp(t)
	b.plTracks = b.plTracks[:1]
	b.statusMsg = ""
	b.handlePlaylistTracksKey(runeMsg("D"))
	if len(b.plTracks) != 1 || b.statusMsg != "" {
		t.Fatalf("single-entry dedupe changed state")
	}
}

func TestPlaylistDedupeClearsFilterAndLocalizedStatus(t *testing.T) {
	old := ActiveLang()
	defer SetLang(old)
	SetLang(LangZH)
	a, _ := playlistDedupeApp(t)
	a.plSearchQuery = "alp"
	a.searchInput.SetValue("alp")
	a.plFiltered = []int{0, 2}
	a.handlePlaylistTracksKey(runeMsg("D"))
	if a.plSearchQuery != "" || a.plFiltered != nil {
		t.Fatalf("filter not cleared: %q %v", a.plSearchQuery, a.plFiltered)
	}
	if !strings.Contains(a.statusMsg, "Road") || !strings.Contains(a.statusMsg, "1") {
		t.Fatalf("zh status = %q", a.statusMsg)
	}
}

func TestPlaylistDedupeUndoExpiredAfterChange(t *testing.T) {
	a, _ := playlistDedupeApp(t)
	a.handlePlaylistTracksKey(runeMsg("D"))
	a.undoRemove.expiresAt = time.Now().Add(-time.Second)
	a.handlePlaylistTracksKey(runeMsg("u"))
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("expired status = %q", a.statusMsg)
	}
	if got := playlistIDs(a.plTracks); got != "b,a-flac,c" {
		t.Fatalf("expired undo restored order: %s", got)
	}
}

func TestPlaylistDedupeKeymapScopes(t *testing.T) {
	a, _ := playlistDedupeApp(t)
	if got, ok := registry.Resolve([]Scope{scopePlaylistTracks, scopeTracklist, scopeGlobal}, runeMsg("D"), a); !ok || got != actionPlaylistDedupe {
		t.Fatalf("playlist D = %q, want playlist.dedupe", got)
	}
	if got, ok := registry.Resolve([]Scope{scopeOverlayQueue, scopeGlobal}, runeMsg("D"), a); !ok || got != actionQueueDedupe {
		t.Fatalf("queue D = %q, want queue.dedupe", got)
	}
	if got, ok := registry.Resolve([]Scope{scopeLocalTracks, scopeTracklist, scopeGlobal}, runeMsg("D"), a); ok && got == actionPlaylistDedupe {
		t.Fatalf("local view resolved D to playlist.dedupe")
	}
	if descOf(actionPlaylistDedupe) == "" {
		t.Fatal("playlist.dedupe has no description")
	}
	found := false
	for _, sec := range a.helpSectionsRendered(scopePlaylistTracks) {
		for _, h := range sec.rows {
			if h.action == actionPlaylistDedupe && h.key == "D" {
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("playlist help missing D -> playlist.dedupe row")
	}
}
