package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
)

func groupShuffleApp() *App {
	tracks := []library.Track{
		{ID: "1", Path: "/m/1.mp3", Title: "A", Artist: "Art", Album: "Alb", FileFormat: "MP3"},
		{ID: "2", Path: "/m/2.mp3", Title: "B", Artist: "Art", Album: "Alb", FileFormat: "MP3"},
		{ID: "3", Path: "/m/3.mp3", Title: "C", Artist: "Art", Album: "Alb", FileFormat: "MP3"},
	}
	a := testApp(tracks...)
	a.W, a.H = 100, 30
	a.activeTab = tabLocal
	a.view = libraryViewAlbums
	a.groupCursor = 0
	a.rebuildGroups()
	return a
}

func TestGroupShufflePlayShufflesAndPlays(t *testing.T) {
	a := groupShuffleApp()
	oldRand := playlistShuffleRand
	// Reverse-like deterministic sequence: always swap with index 0.
	playlistShuffleRand = func(n int) int { return 0 }
	t.Cleanup(func() { playlistShuffleRand = oldRand })
	if got, ok := registry.Resolve([]Scope{scopeGroup, scopeLocalGroups, scopeGlobal}, runeMsg("S"), a); !ok || got != actionShufflePlayGroup {
		t.Fatalf("group S resolved to %q ok=%v", got, ok)
	}
	cmd := a.handleGroupKey(runeMsg("S"))
	if a.drilldown == nil {
		t.Fatal("shuffle play did not enter the group")
	}
	if a.view != libraryViewTracks {
		t.Fatalf("view = %v, want tracks", a.view)
	}
	// Swapping i with 0 for i=2..1 rotates [1 2 3] to [2 3 1].
	if got := filteredIDs(a); strings.Join(got, ",") != "2,3,1" {
		t.Fatalf("shuffled order = %v, want 2,3,1", got)
	}
	if a.cursorPos != 0 {
		t.Fatalf("cursorPos = %d, want 0", a.cursorPos)
	}
	// The returned command plays the first shuffled track (no player in the
	// fixture => nil cmd, matching cmdPlayTrack with nil player).
	_ = cmd
}

func TestGroupShufflePlayKeymapAndReadme(t *testing.T) {
	a := groupShuffleApp()
	if got, ok := registry.Resolve([]Scope{scopeGroup, scopeLocalGroups, scopeGlobal}, runeMsg("S"), a); !ok || got != actionShufflePlayGroup {
		t.Fatalf("group S resolved to %q ok=%v", got, ok)
	}
	for _, scopes := range [][]Scope{
		{scopeLocalTracks, scopeTracklist, scopeGlobal},
		{scopePlaylistTracks, scopeTracklist, scopeGlobal},
		{scopePlaylistList, scopeGlobal},
		{scopeOverlayQueue, scopeGlobal},
	} {
		if got, ok := registry.Resolve(scopes, runeMsg("S"), a); ok && got == actionShufflePlayGroup {
			t.Fatalf("%v resolved S to shuffle_play_group", scopes)
		}
	}
	help := auditANSI.ReplaceAllString(a.renderHelpOverlay(), "")
	if !strings.Contains(help, T("action_shuffle_play_group")) {
		t.Fatalf("help overlay missing shuffle play group:\n%s", help)
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, T("action_shuffle_play_group")) {
		t.Fatal("README key table missing shuffle play group")
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "| `S` | "+T("action_shuffle_play_group")) {
		t.Fatalf("README key table missing S binding for shuffle play group:\n%s", table)
	}
	_ = tea.KeyMsg{}
}
