package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func TestQueueExportWritesM3UInOrder(t *testing.T) {
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)
	a := testApp(
		library.Track{ID: "t1", Path: "/m/t1.mp3", Title: "One", Artist: "Art"},
		library.Track{ID: "t2", Path: "/m/t2.mp3", Title: "Two", Artist: "Art"},
	)
	a.activeOvl = overlayQueue
	a.ids = []string{"t2", "gone", "t1"}
	cmd := a.handleQueueKey(runeMsg("w"))
	if cmd == nil {
		t.Fatal("w in queue returned nil")
	}
	msg := cmd().(playlistExportedMsg)
	if msg.err != nil {
		t.Fatalf("export err = %v", msg.err)
	}
	wantPath := filepath.Join(dataHome, "music-tui", "exports", "Queue.m3u")
	if msg.path != wantPath {
		t.Fatalf("path = %q, want %q", msg.path, wantPath)
	}
	data, err := os.ReadFile(wantPath)
	if err != nil {
		t.Fatal(err)
	}
	want := "#EXTM3U\n#EXTINF:0,Art - Two\n/m/t2.mp3\n#EXTINF:0,Art - One\n/m/t1.mp3\n"
	if string(data) != want {
		t.Fatalf("m3u = %q, want %q", string(data), want)
	}
	a.Update(msg)
	if !strings.Contains(a.statusMsg, wantPath) {
		t.Fatalf("status = %q", a.statusMsg)
	}
	// Empty queue still writes a header-only file.
	a.ids = nil
	emptyMsg := a.handleQueueKey(runeMsg("w"))().(playlistExportedMsg)
	if emptyMsg.err != nil {
		t.Fatalf("empty export err = %v", emptyMsg.err)
	}
	if data, _ := os.ReadFile(emptyMsg.path); string(data) != "#EXTM3U\n" {
		t.Fatalf("empty m3u = %q", string(data))
	}
}

func TestRecentAndTopPlayedExportWriteM3U(t *testing.T) {
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)
	a, _ := exportTestApp(t, dataHome)
	a.activeOvl = overlayRecent
	a.recentTracks = []library.Track{
		{ID: "t2", Path: "/m/t2.mp3", Title: "Two", Artist: "Art"},
		{ID: "t1", Path: "/m/t1.mp3", Title: "One", Artist: "Art"},
	}
	msg := a.handleRecentKey(runeMsg("w"))().(playlistExportedMsg)
	if msg.err != nil {
		t.Fatalf("recent export err = %v", msg.err)
	}
	wantRecent := filepath.Join(dataHome, "music-tui", "exports", "Recently Played.m3u")
	if msg.path != wantRecent {
		t.Fatalf("recent path = %q, want %q", msg.path, wantRecent)
	}
	if data, _ := os.ReadFile(wantRecent); !strings.Contains(string(data), "/m/t2.mp3\n#EXTINF:0,Art - One\n/m/t1.mp3\n") {
		t.Fatalf("recent m3u = %q", string(data))
	}

	a.activeOvl = overlayTopPlayed
	a.tpEntries = []store.PlayStatEntry{
		{Track: library.Track{ID: "t1", Path: "/m/t1.mp3", Title: "One", Artist: "Art"}, PlayCount: 3},
		{Track: library.Track{ID: "t2", Path: "/m/t2.mp3", Title: "Two", Artist: "Art"}, PlayCount: 1},
	}
	topMsg := a.handleTopPlayedKey(runeMsg("w"))().(playlistExportedMsg)
	if topMsg.err != nil {
		t.Fatalf("top export err = %v", topMsg.err)
	}
	wantTop := filepath.Join(dataHome, "music-tui", "exports", "Most played.m3u")
	if topMsg.path != wantTop {
		t.Fatalf("top path = %q, want %q", topMsg.path, wantTop)
	}
	if data, _ := os.ReadFile(wantTop); !strings.Contains(string(data), "/m/t1.mp3\n#EXTINF:0,Art - Two\n/m/t2.mp3\n") {
		t.Fatalf("top m3u = %q", string(data))
	}
}

func TestOverlayExportKeymapAndErrors(t *testing.T) {
	a := testApp()
	cases := []struct {
		ovl  overlay
		want ActionID
	}{
		{overlayQueue, actionQueueExport},
		{overlayRecent, actionReplayExport},
		{overlayTopPlayed, actionTopPlayedExport},
	}
	for _, tc := range cases {
		a.activeOvl = tc.ovl
		got, ok := registry.Resolve(a.activeScopes(), runeMsg("w"), a)
		if !ok || got != tc.want {
			t.Fatalf("overlay %v: w resolved to %q, want %s", tc.ovl, got, tc.want)
		}
	}
	// An unwritable export location reports the export failure status.
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)
	blocker := filepath.Join(dataHome, "music-tui", "exports")
	if err := os.MkdirAll(filepath.Dir(blocker), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.activeOvl = overlayQueue
	msg := a.handleQueueKey(runeMsg("w"))().(playlistExportedMsg)
	if msg.err == nil {
		t.Fatal("unwritable export location should error")
	}
	a.Update(msg)
	if !strings.Contains(a.statusMsg, "Export failed") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Export queue to M3U") ||
		!strings.Contains(table, "Export recently played to M3U") ||
		!strings.Contains(table, "Export most played to M3U") {
		t.Fatal("README key table missing overlay export labels")
	}
}

func TestQueueExportHonorsFilter(t *testing.T) {
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)
	a := testApp(
		library.Track{ID: "t1", Path: "/m/t1.mp3", Title: "Alpha", Artist: "Art"},
		library.Track{ID: "t2", Path: "/m/t2.mp3", Title: "Beta", Artist: "Art"},
		library.Track{ID: "t3", Path: "/m/t3.mp3", Title: "Gamma", Artist: "Art"},
	)
	a.activeOvl = overlayQueue
	a.ids = []string{"t1", "t2", "t3"}
	a.searchInput.SetValue("alpha")
	a.activeOvl = overlayQueueSearch
	a.applyQueueFilter()
	if a.queueViewLen() != 1 {
		t.Fatalf("filtered view len = %d, want 1", a.queueViewLen())
	}
	msg := a.handleQueueKey(runeMsg("w"))().(playlistExportedMsg)
	if msg.err != nil {
		t.Fatalf("export err = %v", msg.err)
	}
	data, err := os.ReadFile(msg.path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "/m/t1.mp3\n") || strings.Contains(string(data), "/m/t2.mp3") || strings.Contains(string(data), "/m/t3.mp3") {
		t.Fatalf("filtered queue export = %q", string(data))
	}
}

func TestGroupBatchExportSkipsUnchanged(t *testing.T) {
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)
	a := groupExportApp(t, libraryViewAlbums)
	bmsg := a.handleGroupKey(runeMsg("W"))().(groupBatchExportedMsg)
	if bmsg.err != nil || bmsg.count != 2 {
		t.Fatalf("first batch = %+v", bmsg)
	}
	bmsg2 := a.handleGroupKey(runeMsg("W"))().(groupBatchExportedMsg)
	if bmsg2.err != nil || bmsg2.count != 2 {
		t.Fatalf("second batch = %+v", bmsg2)
	}
	if _, err := os.Stat(filepath.Join(bmsg2.dir, "A - Alpha-2.m3u")); !os.IsNotExist(err) {
		t.Fatalf("unchanged batch created a copy: %v", err)
	}
}
