package tui

import (
	"testing"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func addTracksToggleAllApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	st := openActionTestStore(t)
	a := testApp(
		library.Track{ID: "t1", Title: "one", FileFormat: "MP3"},
		library.Track{ID: "t2", Title: "two", FileFormat: "MP3"},
		library.Track{ID: "t3", Title: "three", FileFormat: "MP3"},
	)
	a.st = st
	pl, err := st.CreatePlaylist("Mix")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"t1", "t2", "t3"} {
		if err := st.UpsertTrack(library.Track{ID: id, Title: id, Path: "/m/" + id + ".mp3"}, 1); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.AddTrackToPlaylist(pl.ID, "t1", 0); err != nil {
		t.Fatal(err)
	}
	a.playlists = []store.Playlist{pl}
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	a.plTracks = []library.Track{{ID: "t1", Title: "one"}}
	a.addingTracks = true
	a.addInput = textinput.New()
	a.addDelta = map[string]int{}
	a.applyAddFilter()
	a.addCursor = 0
	return a, st
}

func applyCmd(t *testing.T, a *App, cmd tea.Cmd) {
	t.Helper()
	if cmd == nil {
		return
	}
	msg := cmd()
	if batch, ok := msg.(tea.BatchMsg); ok {
		for _, c := range batch {
			if c == nil {
				continue
			}
			if m := c(); m != nil {
				if _, err := a.Update(m); err != nil {
					t.Fatal(err)
				}
			}
		}
		return
	}
	if _, err := a.Update(msg); err != nil {
		t.Fatal(err)
	}
}

func addTracksToggleAllPlaylistIDs(t *testing.T, st *store.Store, plID string) string {
	t.Helper()
	tracks, err := st.GetPlaylistTracks(plID)
	if err != nil {
		t.Fatal(err)
	}
	return playlistIDs(tracks)
}

func TestAddTracksToggleAllAddsThenRemoves(t *testing.T) {
	a, st := addTracksToggleAllApp(t)
	pl := a.currentPlaylist()

	// One listed track (t2, t3) is absent -> every listed track is ensured:
	// t1 already present, t2 and t3 added.
	applyCmd(t, a, a.handleAddTracksKey(tea.KeyMsg{Type: tea.KeyCtrlA}))
	if a.addDelta["t2"] != 1 || a.addDelta["t3"] != 1 || a.addDelta["t1"] != 0 {
		t.Fatalf("addDelta after Ctrl+A = %v", a.addDelta)
	}
	if got := addTracksToggleAllPlaylistIDs(t, st, pl.ID); got != "t1,t2,t3" {
		t.Fatalf("playlist after bulk add = %s, want t1,t2,t3", got)
	}

	// Now every listed track is present -> Ctrl+A removes them all.
	applyCmd(t, a, a.handleAddTracksKey(tea.KeyMsg{Type: tea.KeyCtrlA}))
	if a.addDelta["t1"] != -1 || a.addDelta["t2"] != -1 || a.addDelta["t3"] != -1 {
		t.Fatalf("addDelta after second Ctrl+A = %v", a.addDelta)
	}
	if got := addTracksToggleAllPlaylistIDs(t, st, pl.ID); got != "" {
		t.Fatalf("playlist after bulk remove = %q, want empty", got)
	}

	// Esc reports the session summary (0 added, 3 removed).
	a.handleAddTracksKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.statusMsg == "" {
		t.Fatal("missing summary status")
	}
}

func TestAddTracksToggleAllEmptyAndFiltered(t *testing.T) {
	a, st := addTracksToggleAllApp(t)
	pl := a.currentPlaylist()

	// Filter matching nothing: no-op.
	a.addInput.SetValue("zzz-no-match")
	a.applyAddFilter()
	if cmd := a.handleAddTracksKey(tea.KeyMsg{Type: tea.KeyCtrlA}); cmd != nil {
		t.Fatal("empty result returned a command")
	}
	if len(a.addDelta) != 0 {
		t.Fatalf("addDelta changed: %v", a.addDelta)
	}

	// Filter matching only t1 (already present): Ctrl+A removes it only.
	a.addInput.SetValue("one")
	a.applyAddFilter()
	applyCmd(t, a, a.handleAddTracksKey(tea.KeyMsg{Type: tea.KeyCtrlA}))
	if a.addDelta["t1"] != -1 || a.addDelta["t2"] != 0 || a.addDelta["t3"] != 0 {
		t.Fatalf("filtered addDelta = %v", a.addDelta)
	}
	if got := addTracksToggleAllPlaylistIDs(t, st, pl.ID); got != "" {
		t.Fatalf("playlist after filtered remove = %q, want empty", got)
	}
}
