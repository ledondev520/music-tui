package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/textinput"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func TestLocalTrackListExportM3U(t *testing.T) {
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)
	a := testApp(
		library.Track{ID: "t1", Path: "/m/1.mp3", Title: "Beta", Artist: "Art"},
		library.Track{ID: "t2", Path: "/m/2.mp3", Title: "Alpha", Artist: "Art"},
		library.Track{ID: "t3", Path: "/m/3.mp3", Title: "Alpha Two", Artist: "Art"},
	)
	a.W, a.H = 100, 30
	// Sort by title then filter to "alpha". (cycleSortOrder needs no store.)
	a.cycleSortOrder()
	a.searchInput.SetValue("alpha")
	a.applyFilter()
	if a.filteredLen() != 2 {
		t.Fatalf("filtered len = %d, want 2", a.filteredLen())
	}
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("w"), a); !ok || got != actionExportM3U {
		t.Fatalf("w in local track list = %q (ok=%v), want library.export_m3u", got, ok)
	}
	cmd := a.handleKey(runeMsg("w"))
	if cmd == nil {
		t.Fatal("w returned nil")
	}
	msg := cmd().(playlistExportedMsg)
	if msg.err != nil {
		t.Fatalf("export err = %v", msg.err)
	}
	wantPath := filepath.Join(dataHome, "music-tui", "exports", "Library.m3u")
	if msg.path != wantPath {
		t.Fatalf("path = %q, want %q", msg.path, wantPath)
	}
	data, err := os.ReadFile(wantPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "/m/2.mp3\n") || !strings.Contains(string(data), "/m/3.mp3\n") || strings.Contains(string(data), "/m/1.mp3") {
		t.Fatalf("m3u = %q", string(data))
	}
	if strings.Index(string(data), "/m/2.mp3") > strings.Index(string(data), "/m/3.mp3") {
		t.Fatalf("filtered export not in title-sorted order: %q", string(data))
	}
	a.Update(msg)
	if !strings.Contains(a.statusMsg, wantPath) {
		t.Fatalf("status = %q", a.statusMsg)
	}
	// Chinese name uses the localized library title.
	SetLang(LangZH)
	defer SetLang(LangEN)
	msg2 := a.handleKey(runeMsg("w"))().(playlistExportedMsg)
	if msg2.err != nil {
		t.Fatalf("zh export err = %v", msg2.err)
	}
	if want := filepath.Join(dataHome, "music-tui", "exports", "音乐库.m3u"); msg2.path != want {
		t.Fatalf("zh path = %q, want %q", msg2.path, want)
	}
	// Empty list writes a header-only file.
	b := testApp()
	b.W, b.H = 100, 30
	emsg := b.handleKey(runeMsg("w"))().(playlistExportedMsg)
	if emsg.err != nil {
		t.Fatalf("empty export err = %v", emsg.err)
	}
	if data, _ := os.ReadFile(emsg.path); string(data) != "#EXTM3U\n" {
		t.Fatalf("empty m3u = %q", string(data))
	}
	SetLang(LangEN)
	if table := ReadmeKeyTables(); !strings.Contains(table, "Export track list to M3U") {
		t.Fatal("README key table missing track list export")
	}
}

func TestPlaylistTrackListExportM3U(t *testing.T) {
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)
	a := testApp(
		library.Track{ID: "t1", Path: "/m/1.mp3", Title: "Beta", Artist: "Art"},
		library.Track{ID: "t2", Path: "/m/2.mp3", Title: "Alpha", Artist: "Art"},
		library.Track{ID: "t3", Path: "/m/3.mp3", Title: "Gamma", Artist: "Art"},
	)
	a.W, a.H = 100, 30
	a.nameInput = textinput.New()
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	a.playlists = []store.Playlist{{ID: "p", Name: "Road"}}
	a.plTracks = []library.Track{a.tracks[0], a.tracks[1], a.tracks[2]}
	a.trackCursor = 0
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("w"), a); !ok || got != actionExportM3U {
		t.Fatalf("w in playlist tracks = %q (ok=%v), want library.export_m3u", got, ok)
	}
	// Filter to "alpha" and export only that visible row.
	a.searchInput.SetValue("alpha")
	a.applyPlaylistFilter()
	cmd := a.handleKey(runeMsg("w"))
	if cmd == nil {
		t.Fatal("w returned nil")
	}
	msg := cmd().(playlistExportedMsg)
	if msg.err != nil {
		t.Fatalf("export err = %v", msg.err)
	}
	wantPath := filepath.Join(dataHome, "music-tui", "exports", "Road.m3u")
	if msg.path != wantPath {
		t.Fatalf("path = %q, want %q", msg.path, wantPath)
	}
	data, err := os.ReadFile(wantPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "/m/2.mp3\n") || strings.Contains(string(data), "/m/1.mp3") || strings.Contains(string(data), "/m/3.mp3") {
		t.Fatalf("playlist m3u = %q", string(data))
	}
	// Favorites uses the canonical English export name.
	b := testApp()
	b.W, b.H = 100, 30
	b.nameInput = textinput.New()
	b.activeTab = tabPlaylist
	b.depth = playlistDepthTracks
	b.playlists = []store.Playlist{{ID: store.FavoritesPlaylistID, Name: "favorites"}}
	b.plTracks = nil
	fmsg := b.handleKey(runeMsg("w"))().(playlistExportedMsg)
	if fmsg.err != nil {
		t.Fatalf("favorites export err = %v", fmsg.err)
	}
	if want := filepath.Join(dataHome, "music-tui", "exports", "Favorites.m3u"); fmsg.path != want {
		t.Fatalf("favorites path = %q, want %q", fmsg.path, want)
	}
}
