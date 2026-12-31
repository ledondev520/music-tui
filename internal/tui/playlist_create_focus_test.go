package tui

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func TestCreatePlaylistFocusesNewPlaylist(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "create-focus.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	plA, err := st.CreatePlaylist("Alpha")
	if err != nil {
		t.Fatal(err)
	}
	plB, err := st.CreatePlaylist("Beta")
	if err != nil {
		t.Fatal(err)
	}
	a := testApp()
	a.st = st
	a.activeTab = tabPlaylist
	a.playlists = []store.Playlist{plA, plB}
	a.listCursor = 0
	a.nameInput = textinput.New()
	a.mqPlRow = NewMarquee("", marqueeSep)

	// N opens the name input; submit creates the playlist and focuses it.
	a.handlePlaylistKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("N")})
	if a.inputMode != playlistInputCreate {
		t.Fatalf("inputMode = %v, want create", a.inputMode)
	}
	a.nameInput.SetValue("Gamma")
	cmd := a.handleNameInputAction(actionCommitName, tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("commit returned nil command")
	}
	msg := cmd().(playlistsLoadedMsg)
	if msg.err != nil {
		t.Fatalf("create error: %v", msg.err)
	}
	if msg.focusPlaylistID == "" {
		t.Fatal("created playlist message carries no focusPlaylistID")
	}
	a.Update(msg)
	if got := a.currentPlaylistForTest(); got == nil || got.Name != "Gamma" {
		t.Fatalf("cursor playlist = %+v, want Gamma", got)
	}
	if a.listCursor != 2 {
		t.Fatalf("listCursor = %d, want 2 (new playlist last row)", a.listCursor)
	}

	// Blank name does not create or move the cursor.
	a.listCursor = 0
	a.handlePlaylistKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("N")})
	a.nameInput.SetValue("   ")
	if cmd := a.handleNameInputAction(actionCommitName, tea.KeyMsg{Type: tea.KeyEnter}); cmd != nil {
		t.Fatal("blank name issued a command")
	}
	if a.listCursor != 0 {
		t.Fatalf("blank name moved cursor to %d", a.listCursor)
	}
	pls, _ := st.GetPlaylists()
	if len(pls) != 3 {
		t.Fatalf("playlist count after blank submit = %d, want 3", len(pls))
	}
}

// currentPlaylistForTest returns the playlist under the list cursor.
func (a *App) currentPlaylistForTest() *store.Playlist {
	if a.listCursor < 0 || a.listCursor >= len(a.playlists) {
		return nil
	}
	return &a.playlists[a.listCursor]
}

func TestCreatePlaylistFocusesWithinActiveFilter(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "create-filter.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	for _, name := range []string{"Alpha", "Gamma", "Gamma One"} {
		if _, err := st.CreatePlaylist(name); err != nil {
			t.Fatal(err)
		}
	}
	a := testApp()
	a.st = st
	a.activeTab = tabPlaylist
	pls, _ := st.GetPlaylists()
	a.playlists = pls
	a.nameInput = textinput.New()
	a.mqPlRow = NewMarquee("", marqueeSep)
	a.searchInput = textinput.New()
	a.searchInput.SetValue("Gamma")
	a.applyPlaylistListFilter()
	if a.playlistListViewLen() != 2 {
		t.Fatalf("filtered len = %d, want 2", a.playlistListViewLen())
	}
	a.nameInput.SetValue("Gamma Two")
	msg := a.cmdCreatePlaylist("Gamma Two")().(playlistsLoadedMsg)
	if msg.err != nil {
		t.Fatal(msg.err)
	}
	a.Update(msg)
	if a.listCursor < 0 || a.listCursor >= a.playlistListViewLen() {
		t.Fatalf("filtered cursor = %d, len = %d", a.listCursor, a.playlistListViewLen())
	}
	if got := a.playlistListCursor(); got.Name != "Gamma Two" {
		t.Fatalf("focused playlist = %+v, want Gamma Two", got)
	}

	// A created playlist that does not match the filter clamps to a valid row.
	a.searchInput.SetValue("Beta")
	a.applyPlaylistListFilter()
	if a.playlistListViewLen() != 0 {
		t.Fatalf("Beta filter len = %d, want 0", a.playlistListViewLen())
	}
	msg = a.cmdCreatePlaylist("Zeta")().(playlistsLoadedMsg)
	if msg.err != nil {
		t.Fatal(msg.err)
	}
	a.Update(msg)
	if a.listCursor != 0 {
		t.Fatalf("non-matching create cursor = %d, want 0", a.listCursor)
	}
}

func TestCreatePlaylistAndAddFocusesNewPlaylist(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "create-add.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	if err := st.UpsertTrack(library.Track{ID: "t1", Path: "/m/t1.mp3", Title: "One"}, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreatePlaylist("Existing"); err != nil {
		t.Fatal(err)
	}
	a := testApp()
	a.st = st
	a.activeTab = tabPlaylist
	a.mqPlRow = NewMarquee("", marqueeSep)
	msg := a.cmdCreatePlaylistAndAdd("Fresh", "t1")().(playlistsLoadedMsg)
	if msg.err != nil {
		t.Fatal(msg.err)
	}
	if msg.focusPlaylistID == "" {
		t.Fatal("create-and-add carries no focusPlaylistID")
	}
	a.playlists = []store.Playlist{{ID: "e", Name: "Existing"}}
	a.listCursor = 0
	a.Update(msg)
	if a.listCursor != 1 {
		t.Fatalf("listCursor after create-and-add = %d, want 1", a.listCursor)
	}
	if pl := a.currentPlaylistForTest(); pl == nil || pl.Name != "Fresh" {
		t.Fatalf("focused playlist = %+v, want Fresh", pl)
	}
	msg = a.cmdCreatePlaylistAndAddMany("Group", []string{"t1"})().(playlistsLoadedMsg)
	if msg.err != nil {
		t.Fatal(msg.err)
	}
	if msg.focusPlaylistID == "" {
		t.Fatal("create-and-add-many carries no focusPlaylistID")
	}
	a.Update(msg)
	if pl := a.currentPlaylistForTest(); pl == nil || pl.Name != "Group" {
		t.Fatalf("focused playlist after many = %+v, want Group", pl)
	}
}

func TestCreatePlaylistUniqueNamesAndReservedRejected(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "create-unique.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	if _, err := st.CreatePlaylist("Road"); err != nil {
		t.Fatal(err)
	}
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	a := testApp()
	a.st = st
	a.activeTab = tabPlaylist
	a.mqPlRow = NewMarquee("", marqueeSep)
	// Creating "Road" again yields "Road (2)".
	msg := a.cmdCreatePlaylist("  Road  ")().(playlistsLoadedMsg)
	if msg.err != nil {
		t.Fatal(msg.err)
	}
	if msg.focusPlaylistID == "" {
		t.Fatal("no focus id")
	}
	var created string
	for _, p := range msg.playlists {
		if p.ID == msg.focusPlaylistID {
			created = p.Name
		}
	}
	if created != "Road (2)" {
		t.Fatalf("duplicate create name = %q, want Road (2)", created)
	}
	// Reserved name is rejected and creates nothing.
	before, _ := st.GetPlaylists()
	msg = a.cmdCreatePlaylist("Favorites")().(playlistsLoadedMsg)
	if msg.err == nil {
		t.Fatal("reserved name accepted")
	}
	after, _ := st.GetPlaylists()
	if len(after) != len(before) {
		t.Fatalf("playlist count changed on rejected create: %d -> %d", len(before), len(after))
	}
	// Inline create-and-add uses the actual suffixed name in its message.
	msg = a.cmdCreatePlaylistAndAdd("Road", "")().(playlistsLoadedMsg)
	if msg.err != nil {
		t.Fatal(msg.err)
	}
	if msg.successMsg != fmt.Sprintf(T("playlist_created_added"), "Road (3)") {
		t.Fatalf("successMsg = %q, want %q", msg.successMsg, fmt.Sprintf(T("playlist_created_added"), "Road (3)"))
	}
	msg = a.cmdCreatePlaylistAndAddMany("Road", nil)().(playlistsLoadedMsg)
	if msg.err != nil {
		t.Fatal(msg.err)
	}
	if msg.successMsg != fmt.Sprintf(T("playlist_created_added"), "Road (4)") {
		t.Fatalf("many successMsg = %q, want %q", msg.successMsg, fmt.Sprintf(T("playlist_created_added"), "Road (4)"))
	}
}
