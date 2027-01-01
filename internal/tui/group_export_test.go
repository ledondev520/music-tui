package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func groupExportApp(t *testing.T, view libraryView) *App {
	t.Helper()
	a, _ := groupAddToPlaylistApp(t)
	a.view = view
	a.groupsDirty = true
	a.groupCursor = 0
	a.activeGroups()
	return a
}

func TestGroupExportM3U(t *testing.T) {
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)
	a := groupExportApp(t, libraryViewAlbums)
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("w"), a); !ok || got != actionGroupExportM3U {
		t.Fatalf("w in group view = %q (ok=%v), want group export", got, ok)
	}
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("W"), a); !ok || got != actionGroupExportAllM3U {
		t.Fatalf("W in group view = %q (ok=%v), want group export all", got, ok)
	}
	a.activeOvl = overlayNone
	a.view = libraryViewTracks
	if got, ok := registry.Resolve([]Scope{scopeLocalTracks, scopeTracklist, scopeGlobal}, runeMsg("w"), a); ok && (got == actionGroupExportM3U || got == actionGroupExportAllM3U) {
		t.Fatalf("w in track list resolved to group export %q", got)
	}
	a.view = libraryViewAlbums
	cmd := a.handleGroupKey(runeMsg("w"))
	if cmd == nil {
		t.Fatal("w returned nil")
	}
	msg := cmd().(playlistExportedMsg)
	if msg.err != nil {
		t.Fatalf("export err = %v", msg.err)
	}
	wantPath := filepath.Join(dataHome, "music-tui", "exports", "A - Alpha.m3u")
	if msg.path != wantPath {
		t.Fatalf("path = %q, want %q", msg.path, wantPath)
	}
	data, err := os.ReadFile(wantPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "/m/1.mp3\n") || !strings.Contains(string(data), "/m/2.mp3\n") || strings.Contains(string(data), "/m/3.mp3") {
		t.Fatalf("album group m3u = %q", string(data))
	}
	a.Update(msg)
	if !strings.Contains(a.statusMsg, wantPath) {
		t.Fatalf("status = %q", a.statusMsg)
	}
	// Artist view exports by artist name.
	ab := groupExportApp(t, libraryViewArtists)
	acmd := ab.handleGroupKey(runeMsg("w"))
	if acmd == nil {
		t.Fatal("artist w returned nil")
	}
	amsg := acmd().(playlistExportedMsg)
	if amsg.err != nil {
		t.Fatalf("artist export err = %v", amsg.err)
	}
	if want := filepath.Join(dataHome, "music-tui", "exports", "A.m3u"); amsg.path != want {
		t.Fatalf("artist path = %q, want %q", amsg.path, want)
	}
	// Batch export writes one file per group, never overwriting the first.
	acmd2 := ab.handleGroupKey(runeMsg("W"))
	if acmd2 == nil {
		t.Fatal("W returned nil")
	}
	bmsg := acmd2().(groupBatchExportedMsg)
	if bmsg.err != nil || bmsg.count != 2 {
		t.Fatalf("batch msg = %+v", bmsg)
	}
	if wantDir := filepath.Join(dataHome, "music-tui", "exports"); bmsg.dir != wantDir {
		t.Fatalf("batch dir = %q, want %q", bmsg.dir, wantDir)
	}
	// A.m3u already exists with identical bytes (from the single-export
	// above), so the batch reuses it instead of creating A-2.m3u.
	if _, err := os.Stat(filepath.Join(bmsg.dir, "A-2.m3u")); !os.IsNotExist(err) {
		t.Fatalf("unchanged A export should not create A-2.m3u: %v", err)
	}
	if _, err := os.Stat(filepath.Join(bmsg.dir, "B.m3u")); err != nil {
		t.Fatalf("B export missing: %v", err)
	}
	ab.Update(bmsg)
	if !strings.Contains(ab.statusMsg, "2") || !strings.Contains(ab.statusMsg, bmsg.dir) {
		t.Fatalf("batch status = %q", ab.statusMsg)
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Export group to M3U") || !strings.Contains(table, "Export all groups to M3U") {
		t.Fatal("README key table missing group export bindings")
	}
}

func TestGroupExportEmptyNoop(t *testing.T) {
	a := testApp()
	a.view = libraryViewAlbums
	a.groupsDirty = true
	if cmd := a.handleGroupKey(runeMsg("w")); cmd != nil {
		t.Fatal("empty w returned a command")
	}
	if cmd := a.handleGroupKey(runeMsg("W")); cmd != nil {
		t.Fatal("empty W returned a command")
	}
}

func TestSearchHistoryPersistedAcrossRestart(t *testing.T) {
	st := openSettingsStore(t)
	a := newSearchHistoryApp(t)
	a.st = st
	a.recordSearchQuery("s:miles")
	a.recordSearchQuery("a:kind")
	raw, err := st.GetSetting(store.KeySearchHistory)
	if err != nil || raw != `["a:kind","s:miles"]` {
		t.Fatalf("persisted = %q err=%v", raw, err)
	}
	// Simulate restart: NewApp restores the persisted history.
	b := NewApp(nil, st, "/music", nil, nil)
	if len(b.searchHistory) != 2 || b.searchHistory[0] != "a:kind" || b.searchHistory[1] != "s:miles" {
		t.Fatalf("restored history = %v", b.searchHistory)
	}
	// Malformed setting falls back to an empty history.
	if err := st.SetSetting(store.KeySearchHistory, "{bad"); err != nil {
		t.Fatal(err)
	}
	c := NewApp(nil, st, "/music", nil, nil)
	if len(c.searchHistory) != 0 {
		t.Fatalf("malformed history = %v", c.searchHistory)
	}
}
