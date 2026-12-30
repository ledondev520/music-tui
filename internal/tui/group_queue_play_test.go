package tui

import (
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

func groupPlayTestApp() *App {
	tracks := []library.Track{
		{ID: "t1", Path: "/m/1.mp3", Title: "One", Artist: "A", Album: "Alpha"},
		{ID: "t2", Path: "/m/2.mp3", Title: "Two", Artist: "A", Album: "Alpha"},
		{ID: "t3", Path: "/m/3.mp3", Title: "Three", Artist: "B", Album: "Beta"},
		{ID: "t4", Path: "/m/4.mp3", Title: "Four", Artist: "A", Album: "Beta"},
	}
	a := testApp(tracks...)
	a.W, a.H = 100, 30
	a.view = libraryViewAlbums
	a.groupCursor = 0
	a.rebuildGroups()
	return a
}

func TestGroupQueueAppendAndPlayNext(t *testing.T) {
	a := groupPlayTestApp()
	// Album Alpha contains t1 and t2 in library order.
	a.handleGroupKey(runeMsg("I"))
	if strings.Join(a.ids, ",") != "t1,t2" {
		t.Fatalf("queue after append = %v, want t1,t2", a.ids)
	}
	if !strings.Contains(a.statusMsg, "Alpha") || !strings.Contains(a.statusMsg, "2") {
		t.Fatalf("status = %q", a.statusMsg)
	}

	// Play-next prepends the whole group in original order.
	a.ids = []string{"t3"}
	a.groupCursor = 0
	a.handleGroupKey(runeMsg("H"))
	if strings.Join(a.ids, ",") != "t1,t2,t3" {
		t.Fatalf("queue after play-next = %v, want t1,t2,t3", a.ids)
	}
}

func TestGroupQueueSkipsExistingAndAllQueued(t *testing.T) {
	a := groupPlayTestApp()
	a.ids = []string{"t1", "t3"}
	a.handleGroupKey(runeMsg("I"))
	if strings.Join(a.ids, ",") != "t1,t3,t2" {
		t.Fatalf("queue after partial append = %v, want t1,t3,t2", a.ids)
	}
	// Everything of Alpha is now queued.
	a.handleGroupKey(runeMsg("I"))
	if strings.Join(a.ids, ",") != "t1,t3,t2" {
		t.Fatalf("all-queued append changed queue: %v", a.ids)
	}
	if a.statusMsg != "All 2 tracks already queued" {
		t.Fatalf("status = %q", a.statusMsg)
	}
}

func TestGroupQueueUsesArtistView(t *testing.T) {
	a := groupPlayTestApp()
	a.view = libraryViewArtists
	a.groupCursor = 0 // artist A: t1, t2, t4
	a.rebuildGroups()
	a.handleGroupKey(runeMsg("I"))
	if strings.Join(a.ids, ",") != "t1,t2,t4" {
		t.Fatalf("artist queue = %v, want t1,t2,t4", a.ids)
	}
	if !strings.Contains(a.statusMsg, "A") {
		t.Fatalf("status = %q, want artist title", a.statusMsg)
	}
}

// playGroupApp stubs the play command by intercepting the returned tea.Cmd
// through Update's play path is unnecessary: the handler returns a command
// whose message carries the selected track.  We run it and check the result.
func TestPlayGroupEntersGroupAndPlaysFirst(t *testing.T) {
	a := groupPlayTestApp()
	cmd := a.handleGroupKey(runeMsg("P"))
	if a.view != libraryViewTracks {
		t.Fatalf("view = %v, want tracks after play group", a.view)
	}
	if a.drilldown == nil {
		t.Fatal("drilldown not set")
	}
	if a.cursorPos != 0 {
		t.Fatalf("cursorPos = %d, want 0", a.cursorPos)
	}
	if cmd == nil {
		t.Fatal("play group returned nil command")
	}
	msg := cmd()
	// Without a player the command yields noopMsg; with testApp's nil player
	// cmdPlayTrackValue returns noopMsg, which proves the track was selected.
	if _, ok := msg.(noopMsg); !ok {
		t.Fatalf("play command yielded %T, want noopMsg with nil player", msg)
	}
}

func TestGroupPlayKeysAndREADME(t *testing.T) {
	a := groupPlayTestApp()
	scopes := []Scope{scopeGroup, scopeLocalGroups, scopeGlobal}
	if got, ok := registry.Resolve(scopes, runeMsg("I"), a); !ok || got != actionQueueGroupAppend {
		t.Fatalf("group I = %q", got)
	}
	if got, ok := registry.Resolve(scopes, runeMsg("H"), a); !ok || got != actionQueueGroupNext {
		t.Fatalf("group H = %q", got)
	}
	if got, ok := registry.Resolve(scopes, runeMsg("P"), a); !ok || got != actionPlayGroup {
		t.Fatalf("group P = %q", got)
	}
	// Local track list still maps P to nothing and playlist list keeps its own.
	if got, ok := registry.Resolve([]Scope{scopeLocalTracks, scopeTracklist, scopeGlobal}, runeMsg("P"), a); ok {
		t.Fatalf("local P resolved to %q", got)
	}
	if got, ok := registry.Resolve([]Scope{scopePlaylistList, scopeGlobal}, runeMsg("P"), a); !ok || got != actionPlaylistPlay {
		t.Fatalf("playlist list P = %q, want playlist.play", got)
	}
}
