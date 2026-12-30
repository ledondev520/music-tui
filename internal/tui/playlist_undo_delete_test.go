package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func undoDeleteTestApp(t *testing.T) (*App, *store.Store, store.Playlist) {
	t.Helper()
	st := openActionTestStore(t)
	tracks := []library.Track{
		{ID: "t1", Path: "/m/1.mp3", Title: "One"},
		{ID: "t2", Path: "/m/2.mp3", Title: "Two"},
	}
	for i, tr := range tracks {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := st.CreatePlaylist("Keep"); err != nil {
		t.Fatal(err)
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
	a.W, a.H = 100, 30
	a.st = st
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.mqPlRow = NewMarquee("", marqueeSep)
	pls, err := st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	a.playlists = pls
	for i := range a.playlists {
		if a.playlists[i].ID == pl.ID {
			a.listCursor = i
		}
	}
	return a, st, pl
}

func deleteAndApply(t *testing.T, a *App) {
	t.Helper()
	a.handlePlaylistKey(runeMsg("d"))
	if a.activeOvl != overlayDeletePlaylist {
		t.Fatalf("delete confirm not open: %v", a.activeOvl)
	}
	cmd := a.handleDeletePlaylistKey(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("confirm returned nil")
	}
	if _, err := a.Update(cmd()); err != nil {
		t.Fatal(err)
	}
}

func TestPlaylistDeleteUndoRestoresPlaylist(t *testing.T) {
	a, st, pl := undoDeleteTestApp(t)
	deleteAndApply(t, a)
	if _, err := st.GetPlaylistByName("Road"); err == nil {
		t.Fatal("playlist still exists after delete")
	}
	cmd := a.handlePlaylistKey(runeMsg("u"))
	if cmd == nil {
		t.Fatal("undo returned nil")
	}
	msg := cmd().(playlistsLoadedMsg)
	if msg.err != nil {
		t.Fatalf("restore error: %v", msg.err)
	}
	if _, err := a.Update(msg); err != nil {
		t.Fatal(err)
	}
	restored, err := st.GetPlaylistByName("Road")
	if err != nil {
		t.Fatalf("restored playlist missing: %v", err)
	}
	if restored.ID != pl.ID {
		t.Fatalf("restored ID = %s, want %s", restored.ID, pl.ID)
	}
	tracks, err := st.GetPlaylistTracks(restored.ID)
	if err != nil || len(tracks) != 2 || tracks[0].ID != "t1" || tracks[1].ID != "t2" {
		t.Fatalf("restored tracks = %+v, %v", tracks, err)
	}
	// Original list position preserved: Keep, Road.
	pls, _ := st.GetPlaylists()
	if len(pls) != 3 || pls[2].ID != pl.ID {
		t.Fatalf("restored order = %+v", pls)
	}
	if a.currentPlaylist().ID != pl.ID {
		t.Fatalf("cursor on %s, want restored %s", a.currentPlaylist().ID, pl.ID)
	}
	if !strings.Contains(a.statusMsg, "Road") {
		t.Fatalf("status = %q, want restored name", a.statusMsg)
	}
	if a.undoDelete != nil {
		t.Fatal("undo snapshot not consumed")
	}
}

func TestPlaylistDeleteUndoExpiredAndNoSnapshot(t *testing.T) {
	a := testApp()
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.handlePlaylistKey(runeMsg("u"))
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("no-snapshot status = %q", a.statusMsg)
	}

	b, _, _ := undoDeleteTestApp(t)
	deleteAndApply(t, b)
	b.undoDelete.expiresAt = time.Now().Add(-time.Second)
	b.handlePlaylistKey(runeMsg("u"))
	if b.statusMsg != T("undo_expired") {
		t.Fatalf("expired status = %q", b.statusMsg)
	}
	if _, err := b.st.GetPlaylistByName("Road"); err == nil {
		t.Fatal("expired undo restored the playlist")
	}
}

func TestPlaylistDeleteUndoLatestDeletionWins(t *testing.T) {
	a, st, first := undoDeleteTestApp(t)
	if _, err := st.CreatePlaylist("Second"); err != nil {
		t.Fatal(err)
	}
	pls, _ := st.GetPlaylists()
	a.playlists = pls
	a.listCursor = len(pls) - 1 // Second
	deleteAndApply(t, a)
	// delete first as well by selecting it.
	for i := range a.playlists {
		if a.playlists[i].ID == first.ID {
			a.listCursor = i
		}
	}
	deleteAndApply(t, a)
	cmd := a.handlePlaylistKey(runeMsg("u"))
	if cmd == nil {
		t.Fatal("undo returned nil")
	}
	msg := cmd().(playlistsLoadedMsg)
	if _, err := a.Update(msg); err != nil {
		t.Fatal(err)
	}
	if _, err := st.GetPlaylistByName("Second"); err == nil {
		t.Fatal("older deleted playlist Second should stay deleted")
	}
	got, err := st.GetPlaylistByName("Road")
	if err != nil || got.ID != first.ID {
		t.Fatalf("latest deleted playlist Road not restored: %+v, %v", got, err)
	}
}

func TestPlaylistDeleteUndoAfterIDReusedExpires(t *testing.T) {
	a, st, pl := undoDeleteTestApp(t)
	deleteAndApply(t, a)
	if a.undoDelete == nil {
		t.Fatal("delete did not arm undo snapshot")
	}
	snap := a.undoDelete.snapshot
	// Recreate the playlist with the same ID before undo runs.
	if _, err := st.RestorePlaylist(snap); err != nil {
		t.Fatal(err)
	}
	cmd := a.handlePlaylistKey(runeMsg("u"))
	if cmd == nil {
		t.Fatal("undo returned nil")
	}
	msg := cmd().(playlistsLoadedMsg)
	if msg.err != nil {
		t.Fatalf("reused-ID restore reported error: %v", msg.err)
	}
	if _, err := a.Update(msg); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetPlaylistByName("Road")
	if err != nil || got.ID != pl.ID {
		t.Fatalf("existing playlist lost: %+v, %v", got, err)
	}
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("status = %q, want undo expired", a.statusMsg)
	}
}

func TestPlaylistDeleteUndoUnderListFilter(t *testing.T) {
	a, st, _ := undoDeleteTestApp(t)
	a.plListQuery = "road"
	a.plListFiltered = []int{2}
	a.listCursor = 0
	deleteAndApply(t, a)
	// Filter now matches nothing; undo is still reachable from the list level.
	cmd := a.handlePlaylistKey(runeMsg("u"))
	if cmd == nil {
		t.Fatal("undo returned nil under filter")
	}
	msg := cmd().(playlistsLoadedMsg)
	if _, err := a.Update(msg); err != nil {
		t.Fatal(err)
	}
	if _, err := st.GetPlaylistByName("Road"); err != nil {
		t.Fatalf("filtered undo did not restore: %v", err)
	}
}

func TestPlaylistUndoDeleteKeymapAndREADME(t *testing.T) {
	if got, ok := registry.Resolve([]Scope{scopePlaylistList, scopeGlobal}, runeMsg("u"), testApp()); !ok || got != actionPlaylistUndoDelete {
		t.Fatalf("playlist.list u = %q, want playlist.undo_delete", got)
	}
	if got, ok := registry.Resolve([]Scope{scopePlaylistTracks, scopeTracklist, scopeGlobal}, runeMsg("u"), testApp()); !ok || got != actionPlaylistUndo {
		t.Fatalf("playlist.tracks u = %q, want playlist.undo", got)
	}
}
