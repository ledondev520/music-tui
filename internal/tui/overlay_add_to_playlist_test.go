package tui

import (
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func overlayAddApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	st := openActionTestStore(t)
	tracks := []library.Track{
		{ID: "t1", Path: "/m/1.mp3", Title: "One", Artist: "A", Album: "Alpha"},
		{ID: "t2", Path: "/m/2.mp3", Title: "Two", Artist: "B", Album: "Beta"},
		{ID: "t3", Path: "/m/3.mp3", Title: "Three", Artist: "C", Album: "Gamma"},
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
	a.st = st
	a.nameInput = textinput.New()
	a.W, a.H = 100, 30
	a.playlists = pls
	a.ids = []string{"t1", "t2", "t3"}
	return a, st
}

func selectMix(a *App) {
	for i := range a.ovlPlaylists {
		if a.ovlPlaylists[i].Name == "Mix" {
			a.ovlPlCursor = i
		}
	}
}

func TestOverlayAddToPlaylistKeymap(t *testing.T) {
	a, _ := overlayAddApp(t)
	for _, ovl := range []overlay{overlayQueue, overlayRecent, overlayTopPlayed} {
		a.activeOvl = ovl
		if got, ok := registry.Resolve(a.activeScopes(), runeMsg("a"), a); !ok || got != actionAddToPlaylist {
			t.Fatalf("overlay %v: a resolved to %q, want %s", ovl, got, actionAddToPlaylist)
		}
	}
	// Local track list keeps library.add_to_playlist; group view keeps the
	// dedicated whole-group action.
	a.activeOvl = overlayNone
	a.activeTab = tabLocal
	a.view = libraryViewTracks
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("a"), a); !ok || got != actionAddToPlaylist {
		t.Fatalf("local tracks a = %q, want %s", got, actionAddToPlaylist)
	}
	a.view = libraryViewAlbums
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("a"), a); !ok || got != actionAddGroupToPlaylist {
		t.Fatalf("group a = %q, want %s", got, actionAddGroupToPlaylist)
	}
}

func TestQueueOverlayAddToPlaylistSelected(t *testing.T) {
	a, st := overlayAddApp(t)
	a.activeOvl = overlayQueue
	a.cursor = 1 // t2
	cmd := a.handleQueueKey(runeMsg("a"))
	if cmd != nil {
		t.Fatalf("a returned unexpected command")
	}
	if a.activeOvl != overlayAddToPlaylist {
		t.Fatalf("overlay = %v, want add-to-playlist", a.activeOvl)
	}
	if a.ovlTrackID != "t2" || len(a.ovlTrackIDs) != 0 {
		t.Fatalf("captured target = %q / %v, want single t2", a.ovlTrackID, a.ovlTrackIDs)
	}
	selectMix(a)
	msg := a.handleAddToPlaylistKey(tea.KeyMsg{Type: tea.KeyEnter})().(playlistTracksLoadedMsg)
	if msg.err != nil {
		t.Fatal(msg.err)
	}
	mixPl, err := st.GetPlaylistByName("Mix")
	if err != nil {
		t.Fatal(err)
	}
	got, err := st.GetPlaylistTracks(mixPl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != "t2" {
		t.Fatalf("Mix tracks = %v, want [t2]", got)
	}
	if a.statusMsg != "Added to Mix" && a.statusMsg != "已加入 Mix" {
		t.Fatalf("status = %q", a.statusMsg)
	}
	if a.activeOvl != overlayNone {
		t.Fatal("add overlay stayed open after confirm")
	}
	if len(a.ids) != 3 || a.ids[0] != "t1" || a.ids[2] != "t3" {
		t.Fatalf("queue order changed: %v", a.ids)
	}
}

func TestQueueOverlayAddToPlaylistFiltered(t *testing.T) {
	a, _ := overlayAddApp(t)
	a.activeOvl = overlayQueue
	a.searchInput.SetValue("three")
	a.applyQueueFilter()
	a.cursor = 0
	_ = a.handleQueueKey(runeMsg("a"))
	if a.activeOvl != overlayAddToPlaylist || a.ovlTrackID != "t3" {
		t.Fatalf("filtered target = %q (ovl %v), want t3", a.ovlTrackID, a.activeOvl)
	}
}

func TestQueueOverlayAddToPlaylistMissingTrack(t *testing.T) {
	a, _ := overlayAddApp(t)
	a.activeOvl = overlayQueue
	a.ids = []string{"missing", "t2"}
	a.cursor = 0
	if cmd := a.handleQueueKey(runeMsg("a")); cmd != nil {
		t.Fatal("missing entry returned a command")
	}
	if a.activeOvl != overlayQueue {
		t.Fatalf("overlay = %v, want queue overlay kept", a.activeOvl)
	}
	if a.statusMsg != T("queue_missing_track") {
		t.Fatalf("status = %q, want queue_missing_track", a.statusMsg)
	}
}

func TestRecentOverlayAddToPlaylist(t *testing.T) {
	a, st := overlayAddApp(t)
	a.activeOvl = overlayRecent
	a.recentTracks = []library.Track{a.tracks[2], a.tracks[0]}
	a.recentTimes = []time.Time{time.Now(), time.Now().Add(-time.Hour)}
	a.recentCursor = 0 // t3
	_ = a.handleRecentKey(runeMsg("a"))
	if a.activeOvl != overlayAddToPlaylist || a.ovlTrackID != "t3" {
		t.Fatalf("overlay=%v target=%q, want add overlay + t3", a.activeOvl, a.ovlTrackID)
	}
	// Cancel leaves playlists untouched and closes.
	_ = a.handleAddToPlaylistKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayNone {
		t.Fatalf("overlay after cancel = %v", a.activeOvl)
	}
	pls, _ := st.GetPlaylists()
	for _, pl := range pls {
		if pl.TrackCount != 0 {
			t.Fatalf("cancel modified playlist %s (%d tracks)", pl.Name, pl.TrackCount)
		}
	}
	// Reopen and create a new playlist through the shared N flow.
	a.activeOvl = overlayRecent
	a.recentCursor = 1 // t1
	_ = a.handleRecentKey(runeMsg("a"))
	_ = a.handleAddToPlaylistKey(runeMsg("N"))
	if !a.overlayCreating {
		t.Fatal("create mode not armed")
	}
	a.nameInput.SetValue("Fresh")
	cmd := a.handleAddToPlaylistKey(tea.KeyMsg{Type: tea.KeyEnter})
	msg := cmd().(playlistsLoadedMsg)
	if msg.err != nil {
		t.Fatal(msg.err)
	}
	pl, err := st.GetPlaylistByName("Fresh")
	if err != nil {
		t.Fatalf("new playlist missing: %v", err)
	}
	got, _ := st.GetPlaylistTracks(pl.ID)
	if len(got) != 1 || got[0].ID != "t1" {
		t.Fatalf("Fresh tracks = %v, want [t1]", got)
	}
}

func TestRecentOverlayAddToPlaylistMissingTrackNoop(t *testing.T) {
	a, _ := overlayAddApp(t)
	a.activeOvl = overlayRecent
	a.recentTracks = []library.Track{{ID: "gone", Title: "Gone"}}
	a.recentTimes = []time.Time{time.Now()}
	a.recentCursor = 0
	if cmd := a.handleRecentKey(runeMsg("a")); cmd != nil {
		t.Fatal("missing recent track returned a command")
	}
	if a.activeOvl != overlayRecent {
		t.Fatalf("overlay = %v, want recent kept", a.activeOvl)
	}
}

func TestTopPlayedOverlayAddToPlaylist(t *testing.T) {
	a, st := overlayAddApp(t)
	a.activeOvl = overlayTopPlayed
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	a.tpEntries = []store.PlayStatEntry{
		{Track: a.tracks[0], PlayCount: 5, LastPlayedAt: base},
		{Track: a.tracks[1], PlayCount: 3, LastPlayedAt: base},
	}
	a.tpCursor = 1 // t2
	_ = a.handleTopPlayedKey(runeMsg("a"))
	if a.activeOvl != overlayAddToPlaylist || a.ovlTrackID != "t2" {
		t.Fatalf("overlay=%v target=%q, want add overlay + t2", a.activeOvl, a.ovlTrackID)
	}
	selectMix(a)
	msg := a.handleAddToPlaylistKey(tea.KeyMsg{Type: tea.KeyEnter})().(playlistTracksLoadedMsg)
	if msg.err != nil {
		t.Fatal(msg.err)
	}
	mixPl, err := st.GetPlaylistByName("Mix")
	if err != nil {
		t.Fatal(err)
	}
	got, _ := st.GetPlaylistTracks(mixPl.ID)
	if len(got) != 1 || got[0].ID != "t2" {
		t.Fatalf("Mix tracks = %v, want [t2]", got)
	}
	// Missing track in top-played is a no-op.
	a.activeOvl = overlayTopPlayed
	a.tpEntries = []store.PlayStatEntry{{Track: library.Track{ID: "gone", Title: "Gone"}, PlayCount: 1}}
	a.tpCursor = 0
	if cmd := a.handleTopPlayedKey(runeMsg("a")); cmd != nil {
		t.Fatal("missing top-played track returned a command")
	}
	if a.activeOvl != overlayTopPlayed {
		t.Fatalf("overlay = %v, want top-played kept", a.activeOvl)
	}
}

func TestOverlayAddToPlaylistFooterSlotsUnchanged(t *testing.T) {
	a, _ := overlayAddApp(t)
	a.recentTracks = []library.Track{a.tracks[0], a.tracks[1]}
	a.recentTimes = []time.Time{time.Now(), time.Now()}
	a.tpEntries = []store.PlayStatEntry{{Track: a.tracks[0], PlayCount: 2}}
	a.activeOvl = overlayTopPlayed
	wantRecent := []ActionID{actionReplayPlaySel, actionQueueAppend, actionReplayRemove, actionReplayClear, actionReplayClose}
	if got := footerSlots[scopeOverlayRecent]; len(got) != len(wantRecent) {
		t.Fatalf("recent footer slots = %v", got)
	}
	for i, id := range wantRecent {
		if footerSlots[scopeOverlayRecent][i] != id {
			t.Fatalf("recent footer slot %d = %s, want %s", i, footerSlots[scopeOverlayRecent][i], id)
		}
	}
	wantTop := []ActionID{actionTopPlayedPlaySel, actionQueueAppend, actionLike, actionTopPlayedClear, actionTopPlayedClose}
	for i, id := range wantTop {
		if footerSlots[scopeOverlayTopPlayed][i] != id {
			t.Fatalf("top-played footer slot %d = %s, want %s", i, footerSlots[scopeOverlayTopPlayed][i], id)
		}
	}
	// Help overlay for the queue scope lists the new binding.
	a.activeOvl = overlayQueue
	scopes := a.activeScopes()
	if got, ok := registry.Resolve(scopes, runeMsg("a"), a); !ok || got != actionAddToPlaylist {
		t.Fatalf("queue scope a = %q, want %s", got, actionAddToPlaylist)
	}
}
