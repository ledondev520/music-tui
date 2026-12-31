package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func overlayInfoApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	st := openActionTestStore(t)
	tracks := []library.Track{
		{ID: "t1", Path: "/m/1.mp3", Title: "One", Artist: "A", Album: "Alpha", FileFormat: "MP3"},
		{ID: "t2", Path: "/m/2.mp3", Title: "Two", Artist: "B", Album: "Beta", FileFormat: "FLAC"},
		{ID: "t3", Path: "/m/3.mp3", Title: "Three", Artist: "C", Album: "Gamma", FileFormat: "MP3"},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	a := testApp(tracks...)
	a.st = st
	a.W, a.H = 100, 30
	a.searchInput = textinput.New()
	a.ids = []string{"t1", "t2", "t3"}
	return a, st
}

func TestOverlayTrackInfoKeymap(t *testing.T) {
	a, _ := overlayInfoApp(t)
	for _, ovl := range []overlay{overlayQueue, overlayRecent, overlayTopPlayed} {
		a.activeOvl = ovl
		if got, ok := registry.Resolve(a.activeScopes(), runeMsg("i"), a); !ok || got != actionTrackInfo {
			t.Fatalf("overlay %v: i resolved to %q, want %s", ovl, got, actionTrackInfo)
		}
	}
	// Inside the info overlay i still closes it (via overlay.cancel or the
	// display-only overlay.info_close chip binding), never track info.
	a.activeOvl = overlayInfo
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("i"), a); !ok || (got != actionInfoClose && got != actionCancel) {
		t.Fatalf("info overlay i = %q, want close action", got)
	}
	// Help overlay does not resolve i to track info.
	a.activeOvl = overlayHelp
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("i"), a); ok && got == actionTrackInfo {
		t.Fatalf("help overlay i resolved to %s", got)
	}
}

func TestQueueOverlayTrackInfo(t *testing.T) {
	a, _ := overlayInfoApp(t)
	a.activeOvl = overlayQueue
	a.cursor = 1 // t2
	cmd := a.handleQueueKey(runeMsg("i"))
	if cmd == nil {
		t.Fatal("i in queue overlay returned nil (stats load expected)")
	}
	if a.activeOvl != overlayInfo {
		t.Fatalf("overlay = %v, want info", a.activeOvl)
	}
	if msg, ok := cmd().(trackStatsLoadedMsg); !ok || msg.trackID != "t2" {
		t.Fatalf("stats cmd = %#v, want t2", cmd())
	}
	out := auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if !strings.Contains(out, "Two") || !strings.Contains(out, "Beta") {
		t.Fatalf("info overlay missing t2 fields:\n%s", out)
	}
	// Moving the underlying cursor while open must not change the rendered track.
	a.cursor = 2
	out = auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if !strings.Contains(out, "Two") || strings.Contains(out, "Three") {
		t.Fatalf("info overlay followed underlying cursor:\n%s", out)
	}
	// Close clears the captured target and restores the queue overlay.
	a.handleInfoKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.infoOverlayTrackID != "" {
		t.Fatalf("infoOverlayTrackID = %q after close, want empty", a.infoOverlayTrackID)
	}
	if a.activeOvl != overlayNone {
		t.Fatalf("overlay after close = %v, want none", a.activeOvl)
	}
}

func TestQueueOverlayTrackInfoFilteredAndMissing(t *testing.T) {
	a, _ := overlayInfoApp(t)
	a.activeOvl = overlayQueue
	a.searchInput.SetValue("three")
	a.applyQueueFilter()
	a.cursor = 0
	_ = a.handleQueueKey(runeMsg("i"))
	if a.infoOverlayTrackID != "t3" {
		t.Fatalf("filtered info target = %q, want t3", a.infoOverlayTrackID)
	}
	// Missing queue entry: no-op.
	b, _ := overlayInfoApp(t)
	b.activeOvl = overlayQueue
	b.ids = []string{"missing", "t2"}
	b.cursor = 0
	if cmd := b.handleQueueKey(runeMsg("i")); cmd != nil {
		t.Fatal("missing entry returned a command")
	}
	if b.activeOvl != overlayQueue {
		t.Fatalf("overlay = %v, want queue overlay kept", b.activeOvl)
	}
}

func TestRecentOverlayTrackInfo(t *testing.T) {
	a, _ := overlayInfoApp(t)
	a.activeOvl = overlayRecent
	a.recentTracks = []library.Track{a.tracks[2], a.tracks[0]}
	a.recentTimes = []time.Time{time.Now(), time.Now().Add(-time.Hour)}
	a.recentCursor = 1 // t1
	cmd := a.handleRecentKey(runeMsg("i"))
	if a.activeOvl != overlayInfo || a.infoOverlayTrackID != "t1" {
		t.Fatalf("overlay=%v target=%q, want info + t1", a.activeOvl, a.infoOverlayTrackID)
	}
	if msg, ok := cmd().(trackStatsLoadedMsg); !ok || msg.trackID != "t1" {
		t.Fatalf("stats cmd = %#v, want t1", cmd())
	}
	out := auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if !strings.Contains(out, "One") {
		t.Fatalf("info overlay missing t1:\n%s", out)
	}
	// Help over info returns to info with the captured track intact.
	a.handleKey(runeMsg("?"))
	if a.activeOvl != overlayHelp {
		t.Fatalf("help did not open, overlay=%v", a.activeOvl)
	}
	a.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayInfo || a.infoOverlayTrackID != "t1" {
		t.Fatalf("after help overlay=%v target=%q, want info + t1", a.activeOvl, a.infoOverlayTrackID)
	}
	// i closes the info overlay.
	a.handleKey(runeMsg("i"))
	if a.activeOvl != overlayNone || a.infoOverlayTrackID != "" {
		t.Fatalf("after i overlay=%v target=%q, want none + empty", a.activeOvl, a.infoOverlayTrackID)
	}
	// A history row that left the library is a no-op.
	b, _ := overlayInfoApp(t)
	b.activeOvl = overlayRecent
	b.recentTracks = []library.Track{{ID: "gone", Title: "Gone"}}
	b.recentTimes = []time.Time{time.Now()}
	b.recentCursor = 0
	if cmd := b.handleRecentKey(runeMsg("i")); cmd != nil {
		t.Fatal("missing recent track returned a command")
	}
	if b.activeOvl != overlayRecent {
		t.Fatalf("overlay = %v, want recent kept", b.activeOvl)
	}
}

func TestTopPlayedOverlayTrackInfo(t *testing.T) {
	a, _ := overlayInfoApp(t)
	a.activeOvl = overlayTopPlayed
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	a.tpEntries = []store.PlayStatEntry{
		{Track: a.tracks[0], PlayCount: 5, LastPlayedAt: base},
		{Track: a.tracks[1], PlayCount: 3, LastPlayedAt: base},
	}
	a.tpCursor = 1 // t2
	cmd := a.handleTopPlayedKey(runeMsg("i"))
	if a.activeOvl != overlayInfo || a.infoOverlayTrackID != "t2" {
		t.Fatalf("overlay=%v target=%q, want info + t2", a.activeOvl, a.infoOverlayTrackID)
	}
	if msg, ok := cmd().(trackStatsLoadedMsg); !ok || msg.trackID != "t2" {
		t.Fatalf("stats cmd = %#v, want t2", cmd())
	}
	out := auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if !strings.Contains(out, "Two") {
		t.Fatalf("info overlay missing t2:\n%s", out)
	}
}

func TestOverlayTrackInfoFooterSlotsUnchanged(t *testing.T) {
	for scope, want := range map[Scope]int{
		scopeOverlayQueue:     4,
		scopeOverlayRecent:    5,
		scopeOverlayTopPlayed: 5,
	} {
		if len(footerSlots[scope]) != want {
			t.Fatalf("%s footer slots = %d, want %d", scope, len(footerSlots[scope]), want)
		}
		for _, id := range footerSlots[scope] {
			if id == actionTrackInfo {
				t.Fatalf("%s footer gained track info chip", scope)
			}
		}
	}
}
