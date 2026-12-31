package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func groupAddToPlaylistApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	st := openActionTestStore(t)
	tracks := []library.Track{
		{ID: "t1", Path: "/m/1.mp3", Title: "One", Artist: "A", Album: "Alpha", TrackNumber: "1"},
		{ID: "t2", Path: "/m/2.mp3", Title: "Two", Artist: "A", Album: "Alpha", TrackNumber: "2"},
		{ID: "t3", Path: "/m/3.mp3", Title: "Three", Artist: "B", Album: "Beta", TrackNumber: "1"},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := st.CreatePlaylist("Mix"); err != nil {
		t.Fatal(err)
	}
	pls, err := st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	a := testApp(tracks...)
	a.nameInput = textinput.New()
	a.st = st
	a.W, a.H = 100, 30
	a.activeTab = tabLocal
	a.view = libraryViewAlbums
	a.playlists = pls
	// Groups are rebuilt lazily; force them now.
	a.groupsDirty = true
	a.activeGroups()
	a.groupCursor = 0
	if got := a.activeGroups()[0].Title; got != "Alpha" {
		t.Fatalf("setup group = %q, want Alpha", got)
	}
	return a, st
}

func TestGroupAddToPlaylistOpensOverlayWithGroupIDs(t *testing.T) {
	a, _ := groupAddToPlaylistApp(t)
	cmd := a.handleGroupKey(runeMsg("a"))
	if cmd != nil {
		t.Fatalf("a returned unexpected command")
	}
	if a.activeOvl != overlayAddToPlaylist {
		t.Fatalf("overlay = %v, want add-to-playlist", a.activeOvl)
	}
	if len(a.ovlTrackIDs) != 2 || a.ovlTrackIDs[0] != "t1" || a.ovlTrackIDs[1] != "t2" {
		t.Fatalf("ovlTrackIDs = %v, want [t1 t2]", a.ovlTrackIDs)
	}
	if a.ovlTrackID != "t1" {
		t.Fatalf("ovlTrackID = %q, want t1", a.ovlTrackID)
	}
}

func TestGroupAddToPlaylistConfirmAddsAllInOrder(t *testing.T) {
	a, st := groupAddToPlaylistApp(t)
	_ = a.handleGroupKey(runeMsg("a"))
	// Cursor starts on the first playlist (Favorites, Mix — whichever index
	// holds Mix); select Mix explicitly.
	for i := range a.ovlPlaylists {
		if a.ovlPlaylists[i].Name == "Mix" {
			a.ovlPlCursor = i
		}
	}
	cmd := a.handleAddToPlaylistKey(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("confirm returned nil")
	}
	msg := cmd().(playlistTracksLoadedMsg)
	if msg.err != nil {
		t.Fatalf("add error: %v", msg.err)
	}
	if _, err := a.Update(msg); err != nil {
		t.Fatal(err)
	}
	pl, err := st.GetPlaylistByName("Mix")
	if err != nil {
		t.Fatal(err)
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 2 || tracks[0].ID != "t1" || tracks[1].ID != "t2" {
		t.Fatalf("Mix tracks = %v, want t1,t2", tracks)
	}
	if !strings.Contains(a.statusMsg, "2") || !strings.Contains(a.statusMsg, "Mix") {
		t.Fatalf("status = %q, want count and playlist name", a.statusMsg)
	}
	if a.activeOvl != overlayNone {
		t.Fatalf("overlay still open: %v", a.activeOvl)
	}
}

func TestGroupAddToPlaylistSkipsExisting(t *testing.T) {
	a, st := groupAddToPlaylistApp(t)
	pl, _ := st.GetPlaylistByName("Mix")
	if err := st.AddTrackToPlaylist(pl.ID, "t1", 0); err != nil {
		t.Fatal(err)
	}
	_ = a.handleGroupKey(runeMsg("a"))
	for i := range a.ovlPlaylists {
		if a.ovlPlaylists[i].Name == "Mix" {
			a.ovlPlCursor = i
		}
	}
	msg := a.handleAddToPlaylistKey(tea.KeyMsg{Type: tea.KeyEnter})().(playlistTracksLoadedMsg)
	if _, err := a.Update(msg); err != nil {
		t.Fatal(err)
	}
	tracks, _ := st.GetPlaylistTracks(pl.ID)
	if len(tracks) != 2 || tracks[0].ID != "t1" || tracks[1].ID != "t2" {
		t.Fatalf("tracks after skip = %v, want t1,t2", tracks)
	}
}

func TestGroupAddToPlaylistCreatesNewPlaylist(t *testing.T) {
	a, st := groupAddToPlaylistApp(t)
	_ = a.handleGroupKey(runeMsg("a"))
	_ = a.handleAddToPlaylistKey(runeMsg("N"))
	if !a.overlayCreating {
		t.Fatal("create mode not armed")
	}
	a.nameInput.SetValue("Whole Album")
	cmd := a.handleAddToPlaylistKey(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("create returned nil")
	}
	msg := cmd().(playlistsLoadedMsg)
	if msg.err != nil {
		t.Fatalf("create error: %v", msg.err)
	}
	pl, err := st.GetPlaylistByName("Whole Album")
	if err != nil {
		t.Fatal(err)
	}
	tracks, _ := st.GetPlaylistTracks(pl.ID)
	if len(tracks) != 2 || tracks[0].ID != "t1" || tracks[1].ID != "t2" {
		t.Fatalf("created playlist tracks = %v, want t1,t2", tracks)
	}
	if a.activeOvl != overlayNone || a.overlayCreating {
		t.Fatal("overlay not closed after create")
	}
}

func TestGroupAddToPlaylistCancelLeavesPlaylistsUntouched(t *testing.T) {
	a, st := groupAddToPlaylistApp(t)
	_ = a.handleGroupKey(runeMsg("a"))
	a.handleAddToPlaylistKey(runeMsg("esc"))
	if a.activeOvl != overlayNone {
		t.Fatalf("overlay = %v after cancel", a.activeOvl)
	}
	if len(a.ovlTrackIDs) != 0 || a.ovlTrackID != "" {
		t.Fatalf("target not cleared: %v %q", a.ovlTrackIDs, a.ovlTrackID)
	}
	pl, _ := st.GetPlaylistByName("Mix")
	if tracks, _ := st.GetPlaylistTracks(pl.ID); len(tracks) != 0 {
		t.Fatalf("cancel changed playlist: %v", tracks)
	}
}

func TestGroupAddToPlaylistEmptyGroupNoop(t *testing.T) {
	a, _ := groupAddToPlaylistApp(t)
	a.groupCursor = 99 // out of range
	if cmd := a.handleGroupKey(runeMsg("a")); cmd != nil {
		t.Fatal("out-of-range group issued a command")
	}
	if a.activeOvl == overlayAddToPlaylist {
		t.Fatal("overlay opened for empty group")
	}
}

func TestGroupAddToPlaylistKeymapAndReadme(t *testing.T) {
	a, _ := groupAddToPlaylistApp(t)
	scopes := a.activeScopes()
	if got, ok := registry.Resolve(scopes, runeMsg("a"), a); !ok || got != actionAddGroupToPlaylist {
		t.Fatalf("group a = %q, want %s", got, actionAddGroupToPlaylist)
	}
	b := testApp()
	b.activeTab = tabLocal
	b.view = libraryViewTracks
	if got, ok := registry.Resolve(b.activeScopes(), runeMsg("a"), b); !ok || got != actionAddToPlaylist {
		t.Fatalf("local tracks a = %q, want %s", got, actionAddToPlaylist)
	}
	c := testApp()
	c.activeTab = tabPlaylist
	c.depth = playlistDepthTracks
	if got, ok := registry.Resolve(c.activeScopes(), runeMsg("a"), c); !ok || got != actionPlaylistAddTrack {
		t.Fatalf("playlist tracks a = %q, want %s", got, actionPlaylistAddTrack)
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Add group to playlist") {
		t.Fatal("README key table missing Add group to playlist")
	}
}
