package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func playlistClearApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	st := openActionTestStore(t)
	tracks := []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "Alpha", Artist: "X", Album: "A"},
		{ID: "b", Path: "/m/b.mp3", Title: "Beta", Artist: "Y", Album: "A"},
		{ID: "c", Path: "/m/c.mp3", Title: "Gamma", Artist: "Z", Album: "A"},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	for i := range tracks {
		if err := st.AddTrackToPlaylist(pl.ID, tracks[i].ID, i); err != nil {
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
	a.trackCursor = 1
	return a, st
}

func TestPlaylistClearTracksUndo(t *testing.T) {
	SetLang(LangEN)
	defer SetLang(LangEN)
	a, st := playlistClearApp(t)
	pl := a.currentPlaylist()
	runPlaylistKey(t, a, "C")
	if len(a.plTracks) != 0 {
		t.Fatalf("after clear plTracks = %v", a.plTracks)
	}
	if a.statusMsg != "Cleared 3 tracks from Road" {
		t.Fatalf("status = %q", a.statusMsg)
	}
	if a.undoRemove == nil || a.undoRemove.kind != undoKindClear {
		t.Fatalf("undo snapshot = %#v", a.undoRemove)
	}
	if n, _ := st.PlaylistTrackCount(pl.ID); n != 0 {
		t.Fatalf("store count after clear = %d", n)
	}
	if count := a.playlists[1].TrackCount; count != 0 {
		t.Fatalf("cached playlist count = %d", count)
	}
	// Undo restores the tracks in order, both in memory and in the store.
	runPlaylistKey(t, a, "u")
	if got := playlistIDs(a.plTracks); got != "a,b,c" {
		t.Fatalf("after undo = %s", got)
	}
	if a.statusMsg != T("playlist_order_restored") {
		t.Fatalf("undo status = %q", a.statusMsg)
	}
	stored, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := playlistIDs(stored); got != "a,b,c" {
		t.Fatalf("stored after undo = %s", got)
	}
	if a.trackCursor != 1 {
		t.Fatalf("cursor after undo = %d, want 1", a.trackCursor)
	}
}

func TestPlaylistClearTracksUndoExpiredOrChanged(t *testing.T) {
	SetLang(LangEN)
	a, _ := playlistClearApp(t)
	runPlaylistKey(t, a, "C")
	// Adding a track after the clear invalidates the undo.
	a.plTracks = []library.Track{{ID: "a", Title: "Alpha"}}
	runPlaylistKey(t, a, "u")
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("status = %q, want undo_expired", a.statusMsg)
	}
	if got := playlistIDs(a.plTracks); got != "a" {
		t.Fatalf("playlist changed by expired undo: %s", got)
	}
	// An expired snapshot is rejected too.
	a2, _ := playlistClearApp(t)
	runPlaylistKey(t, a2, "C")
	a2.undoRemove.expiresAt = time.Now().Add(-time.Second)
	runPlaylistKey(t, a2, "u")
	if a2.statusMsg != T("undo_expired") || len(a2.plTracks) != 0 {
		t.Fatalf("expired undo: status=%q tracks=%v", a2.statusMsg, a2.plTracks)
	}
}

func TestPlaylistClearEmptyDoesNothing(t *testing.T) {
	a, _ := playlistClearApp(t)
	a.plTracks = nil
	a.statusMsg = ""
	runPlaylistKey(t, a, "C")
	if a.statusMsg != "" || a.undoRemove != nil {
		t.Fatalf("empty clear: status=%q undo=%#v", a.statusMsg, a.undoRemove)
	}
}

func TestPlaylistClearHelpAndReadme(t *testing.T) {
	SetLang(LangZH)
	defer SetLang(LangEN)
	bd, ok := registry.bindingFor(actionPlaylistClearTracks)
	if !ok || !strings.Contains(T(bd.DescKey), "清空") {
		t.Fatalf("binding = %+v", bd)
	}
	if !strings.Contains(ReadmeKeyTables(), "清空歌单曲目") && !strings.Contains(ReadmeKeyTables(), "清空歌单曲目（u 撤销）") {
		// README tables list the short label; check the Chinese hint.
		if !strings.Contains(ReadmeKeyTables(), "| `C` | 清空 |") {
			t.Fatalf("README key tables missing clear binding")
		}
	}
}
