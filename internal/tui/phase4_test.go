package tui

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func keyMsg(s string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func TestPlaylistMoveKeys(t *testing.T) {
	a := testApp(
		library.Track{ID: "a", Title: "a"},
		library.Track{ID: "b", Title: "b"},
	)
	a.playlists = []store.Playlist{{ID: "p", Name: "P"}}
	a.plTracks = []library.Track{{ID: "a", Title: "a"}, {ID: "b", Title: "b"}}
	a.trackCursor = 0
	ctx := a.playlistTrackCtx()

	handled, cmd := ctx.OnExtraKeys(a, actionPlaylistMoveDown, keyMsg("J"))
	if !handled || cmd == nil {
		t.Fatal("J did not issue a move")
	}
	if a.trackCursor != 1 {
		t.Fatalf("cursor after J = %d, want 1", a.trackCursor)
	}

	a.trackCursor = 0
	_, cmd = ctx.OnExtraKeys(a, actionPlaylistMoveUp, keyMsg("K"))
	if cmd != nil {
		t.Fatal("K at the first position issued a move")
	}
}

func TestPlaylistUndoWindow(t *testing.T) {
	a := testApp(library.Track{ID: "a", Title: "a"})
	a.playlists = []store.Playlist{{ID: "p", Name: "P"}}
	a.plTracks = []library.Track{{ID: "a", Title: "a"}}
	a.trackCursor = 0
	ctx := a.playlistTrackCtx()

	_, cmd := ctx.OnExtraKeys(a, actionPlaylistRemove, keyMsg("x"))
	if cmd == nil || a.undoRemove == nil {
		t.Fatal("x did not arm undo")
	}
	if a.undoRemove.position != 0 || a.undoRemove.trackID != "a" {
		t.Fatalf("undo state = %#v", a.undoRemove)
	}

	_, cmd = ctx.OnExtraKeys(a, actionPlaylistUndo, keyMsg("u"))
	if cmd == nil {
		t.Fatal("u inside the window did not restore")
	}
	if a.undoRemove != nil {
		t.Fatal("undo state not cleared after restore")
	}
	if a.statusMsg == "" {
		t.Fatal("missing restore status")
	}

	a.undoRemove = &undoRemove{
		playlistID: "p",
		trackID:    "a",
		position:   0,
		title:      "a",
		expiresAt:  time.Now().Add(-time.Second),
	}
	_, cmd = ctx.OnExtraKeys(a, actionPlaylistUndo, keyMsg("u"))
	if cmd != nil {
		t.Fatal("expired undo issued a command")
	}
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("status = %q, want expired", a.statusMsg)
	}
}

func TestPlaylistUndoScopedToSourcePlaylist(t *testing.T) {
	a := testApp(library.Track{ID: "a", Title: "a"})
	a.playlists = []store.Playlist{{ID: "p1", Name: "One"}, {ID: "p2", Name: "Two"}}
	a.listCursor = 0
	a.plTracks = []library.Track{{ID: "a", Title: "a"}}
	a.trackCursor = 0
	ctx := a.playlistTrackCtx()

	_, cmd := ctx.OnExtraKeys(a, actionPlaylistRemove, keyMsg("x"))
	if cmd == nil || a.undoRemove == nil {
		t.Fatal("x did not arm undo")
	}

	// Switch to playlist 2 within the undo window and press u.
	a.listCursor = 1
	_, cmd = ctx.OnExtraKeys(a, actionPlaylistUndo, keyMsg("u"))
	if cmd != nil {
		t.Fatal("undo in a different playlist issued a restore command")
	}
	if a.undoRemove != nil {
		t.Fatal("cross-playlist undo did not clear the undo record")
	}
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("status = %q, want undo_expired", a.statusMsg)
	}

	// Back in playlist 1 the record is gone, so nothing is restored.
	a.listCursor = 0
	_, cmd = ctx.OnExtraKeys(a, actionPlaylistUndo, keyMsg("u"))
	if cmd != nil {
		t.Fatal("undo after cross-playlist clear issued a restore command")
	}
}

func TestCreatePlaylistFromAddOverlay(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()

	a := testApp(library.Track{ID: "t1", Title: "one"})
	a.st = st
	if err := st.UpsertTrack(library.Track{ID: "t1", Path: "/music/t1.mp3", Title: "one"}, 1); err != nil {
		t.Fatal(err)
	}
	a.nameInput = textinput.New()
	a.activeOvl = overlayAddToPlaylist

	a.handleAddToPlaylistKey(keyMsg("N"))
	if !a.overlayCreating || a.ovlNewTrackID != "t1" {
		t.Fatalf("create mode not armed: %#v", a.PlaylistState)
	}

	a.nameInput.SetValue("Mix")
	cmd := a.handleAddToPlaylistKey(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("create did not issue a command")
	}
	if a.activeOvl != overlayNone || a.overlayCreating {
		t.Fatal("overlay did not close after create")
	}
	msg := cmd().(playlistsLoadedMsg)
	if msg.err != nil {
		t.Fatal(msg.err)
	}

	pls, err := st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	var created *store.Playlist
	for i := range pls {
		if pls[i].Name == "Mix" {
			created = &pls[i]
		}
	}
	if created == nil || created.TrackCount != 1 {
		t.Fatalf("created playlist = %#v, want 1 track", created)
	}
}

func TestDuplicateAddReportsAndKeepsCount(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()

	if err := st.UpsertTrack(library.Track{ID: "t1", Path: "/music/t1.mp3", Title: "one"}, 1); err != nil {
		t.Fatal(err)
	}
	pl, err := st.CreatePlaylist("P")
	if err != nil {
		t.Fatal(err)
	}
	a := &App{st: st}
	if msg := a.cmdAddTrackToPlaylist(pl.ID, "t1")().(playlistTracksLoadedMsg); msg.err != nil || msg.duplicate {
		t.Fatalf("first add = %#v", msg)
	}
	msg := a.cmdAddTrackToPlaylist(pl.ID, "t1")().(playlistTracksLoadedMsg)
	if !msg.duplicate {
		t.Fatal("duplicate add was not reported")
	}
	count, _ := st.PlaylistTrackCount(pl.ID)
	if count != 1 {
		t.Fatalf("count after duplicate = %d, want 1", count)
	}

	pls, _ := st.GetPlaylists()
	for _, p := range pls {
		if p.ID == pl.ID && p.TrackCount != 1 {
			t.Fatalf("cached count = %d, want 1", p.TrackCount)
		}
	}
}

func TestAddToPlaylistOverlayRefreshesAfterLoad(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()

	track := library.Track{ID: "t1", Title: "one", Path: "/music/t1.mp3"}
	a := testApp(track)
	a.st = st
	if err := st.UpsertTrack(track, 1); err != nil {
		t.Fatal(err)
	}
	pl, err := st.CreatePlaylist("Road Trip")
	if err != nil {
		t.Fatal(err)
	}
	a.mqPlRow = NewMarquee("", marqueeSep)

	// Open the picker while a.playlists is still empty (startup path).
	ctx := a.localTrackListCtx()
	_, cmd := ctx.OnExtraKeys(a, actionAddToPlaylist, keyMsg("a"))
	if cmd == nil {
		t.Fatal("opening picker with empty playlists did not trigger a load")
	}
	if a.activeOvl != overlayAddToPlaylist {
		t.Fatalf("overlay = %v, want add-to-playlist", a.activeOvl)
	}
	loaded := cmd().(playlistsLoadedMsg)
	a.Update(loaded)
	if len(a.ovlPlaylists) == 0 {
		t.Fatal("picker list stayed empty after playlists finished loading")
	}
	var cursor int
	for i, p := range a.ovlPlaylists {
		if p.ID == pl.ID {
			cursor = i
		}
	}
	a.ovlPlCursor = cursor
	addCmd := a.handleAddToPlaylistKey(tea.KeyMsg{Type: tea.KeyEnter})
	if addCmd == nil {
		t.Fatal("confirm did not issue an add command")
	}
	msg := addCmd().(playlistTracksLoadedMsg)
	if msg.err != nil {
		t.Fatal(msg.err)
	}
	if got := msg.tracks; len(got) != 1 || got[0].ID != track.ID {
		t.Fatalf("playlist tracks = %#v, want t1", got)
	}
}

func TestAddToPlaylistOverlayLocksOpenedTrack(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()

	t1 := library.Track{ID: "t1", Title: "one", Path: "/music/t1.mp3"}
	t2 := library.Track{ID: "t2", Title: "two", Path: "/music/t2.mp3"}
	a := testApp(t1, t2)
	a.st = st
	if err := st.UpsertTrack(t1, 1); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertTrack(t2, 1); err != nil {
		t.Fatal(err)
	}
	pl, err := st.CreatePlaylist("P")
	if err != nil {
		t.Fatal(err)
	}
	a.playlists = []store.Playlist{pl}
	a.cursorPos = 0

	ctx := a.localTrackListCtx()
	ctx.OnExtraKeys(a, actionAddToPlaylist, keyMsg("a"))
	if a.ovlTrackID != t1.ID {
		t.Fatalf("ovlTrackID = %q, want t1", a.ovlTrackID)
	}
	// Cursor moves behind the overlay.
	a.cursorPos = 1
	addCmd := a.handleAddToPlaylistKey(tea.KeyMsg{Type: tea.KeyEnter})
	if addCmd == nil {
		t.Fatal("confirm did not issue an add command")
	}
	msg := addCmd().(playlistTracksLoadedMsg)
	if msg.err != nil {
		t.Fatal(msg.err)
	}
	if len(msg.tracks) != 1 || msg.tracks[0].ID != t1.ID {
		t.Fatalf("added %#v, want the opened track t1", msg.tracks)
	}
}

func TestAddOverlayCreateCancelClosesWholeOverlay(t *testing.T) {
	a := testApp(library.Track{ID: "t1", Title: "one"})
	a.nameInput = textinput.New()
	a.playlists = []store.Playlist{{ID: "p1", Name: "Mix"}}
	a.activeOvl = overlayAddToPlaylist
	a.ovlPlaylists = a.playlists
	a.ovlTrackID = "t1"

	a.handleAddToPlaylistKey(keyMsg("N"))
	if !a.overlayCreating || a.ovlNewTrackID != "t1" {
		t.Fatalf("create mode not armed: %#v", a.PlaylistState)
	}
	a.nameInput.SetValue("Draft")
	a.handleAddToPlaylistKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayNone {
		t.Fatalf("activeOvl = %v after cancel, want none", a.activeOvl)
	}
	if a.overlayCreating || a.ovlNewTrackID != "" {
		t.Fatalf("create state not cleared: creating=%v newID=%q", a.overlayCreating, a.ovlNewTrackID)
	}
	if a.nameInput.Value() != "" {
		t.Fatalf("name input = %q after cancel, want empty", a.nameInput.Value())
	}
}
