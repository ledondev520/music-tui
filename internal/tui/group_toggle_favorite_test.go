package tui

import (
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func groupToggleFavApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	st := openActionTestStore(t)
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	tracks := []library.Track{
		{ID: "a1", Path: "/m/a1.mp3", Title: "One", Artist: "Alpha", Album: "First"},
		{ID: "a2", Path: "/m/a2.mp3", Title: "Two", Artist: "Alpha", Album: "First"},
		{ID: "b1", Path: "/m/b1.mp3", Title: "Bee", Artist: "Beta", Album: "Second"},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	a := testApp(tracks...)
	a.st = st
	a.W, a.H = 120, 30
	a.activeTab = tabLocal
	a.view = libraryViewAlbums
	a.currentView = viewNormal
	a.rebuildGroups()
	return a, st
}

func TestGroupViewLTogglesWholeGroup(t *testing.T) {
	SetLang(LangEN)
	defer SetLang(LangEN)
	a, st := groupToggleFavApp(t)
	// Select the Alpha / First album group.
	groups := a.activeGroups()
	a.groupCursor = 0
	for i, g := range groups {
		if len(g.IDs) == 2 {
			a.groupCursor = i
			break
		}
	}
	cmd := a.handleGroupKey(runeMsg("L"))
	if cmd == nil {
		t.Fatal("L in group view returned nil")
	}
	msg, ok := cmd().(favoritesGroupChangedMsg)
	if !ok {
		t.Fatalf("L msg = %T, want favoritesGroupChangedMsg", cmd())
	}
	if !msg.favorite || msg.changed != 2 || msg.label == "" {
		t.Fatalf("add msg = %+v, want favorited 2 tracks", msg)
	}
	for _, id := range []string{"a1", "a2"} {
		if in, err := st.IsTrackInPlaylist(store.FavoritesPlaylistID, id); err != nil || !in {
			t.Fatalf("%s not favorited: in=%v err=%v", id, in, err)
		}
	}
	if in, _ := st.IsTrackInPlaylist(store.FavoritesPlaylistID, "b1"); in {
		t.Fatal("other group's track b1 got favorited")
	}
	// Second press removes both members (any-favorited => remove all).
	msg2, ok := a.handleGroupKey(runeMsg("L"))().(favoritesGroupChangedMsg)
	if !ok {
		t.Fatal("second L did not produce favoritesGroupChangedMsg")
	}
	if msg2.favorite || msg2.changed != 2 || msg2.label == "" {
		t.Fatalf("remove msg = %+v, want unfavorited 2 tracks", msg2)
	}
	for _, id := range []string{"a1", "a2"} {
		if in, _ := st.IsTrackInPlaylist(store.FavoritesPlaylistID, id); in {
			t.Fatalf("%s still favorited after second L", id)
		}
	}
}

func TestGroupViewLPartialRemovesOnlyFavorited(t *testing.T) {
	a, st := groupToggleFavApp(t)
	groups := a.activeGroups()
	a.groupCursor = 0
	for i, g := range groups {
		if len(g.IDs) == 2 {
			a.groupCursor = i
			break
		}
	}
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "a1", 0); err != nil {
		t.Fatal(err)
	}
	// a1 is favorited, a2 is not: L removes only a1 and leaves a2 unfavorited.
	msg, ok := a.handleGroupKey(runeMsg("L"))().(favoritesGroupChangedMsg)
	if !ok || msg.favorite || msg.changed != 1 {
		t.Fatalf("partial msg = %+v", msg)
	}
	inA2, _ := st.IsTrackInPlaylist(store.FavoritesPlaylistID, "a2")
	if inA2 {
		t.Fatal("a2 should not have been added when a1 was favorited")
	}
	inA1, _ := st.IsTrackInPlaylist(store.FavoritesPlaylistID, "a1")
	if inA1 {
		t.Fatal("a1 should have been removed")
	}
}

func TestGroupViewLEmptySelectionNoop(t *testing.T) {
	a, _ := groupToggleFavApp(t)
	a.view = libraryViewArtists
	a.rebuildGroups()
	if len(a.activeGroups()) == 0 {
		t.Fatal("fixture has no artist groups")
	}
	// Corrupt cursor beyond groups: no panic and no command.
	a.groupCursor = 99
	if cmd := a.handleGroupKey(runeMsg("L")); cmd != nil {
		if msg, ok := cmd().(favoritesGroupChangedMsg); ok && msg.changed != 0 {
			t.Fatalf("out-of-range group produced %+v", msg)
		}
	}
}
