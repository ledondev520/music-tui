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

func importTestApp(t *testing.T) (*App, *store.Store, string) {
	t.Helper()
	st := openActionTestStore(t)
	dir := t.TempDir()
	for _, id := range []string{"t1", "t2", "t3"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: filepath.Join(dir, id+".mp3"), Title: "Song " + id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	a := testApp()
	a.st = st
	a.W, a.H = 120, 30
	a.nameInput = textinput.New()
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.Update(a.cmdLoadPlaylists()())
	return a, st, dir
}

func TestPlaylistImportKeyOpensInputAndCreatesPlaylist(t *testing.T) {
	a, st, dir := importTestApp(t)
	cmd := a.handlePlaylistListKey(runeMsg("b"))
	if a.inputMode != playlistInputImport {
		t.Fatalf("inputMode = %v, want import", a.inputMode)
	}
	if a.nameInput.Placeholder != T("playlist_import_prompt") {
		t.Fatalf("placeholder = %q", a.nameInput.Placeholder)
	}
	_ = cmd
	m3u := filepath.Join(dir, "Road Mix.m3u")
	content := "#EXTM3U\n#EXTINF:1,A - T\n" + filepath.Join(dir, "t2.mp3") + "\n/missing.mp3\n" + filepath.Join(dir, "t1.mp3") + "\n"
	if err := os.WriteFile(m3u, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	// Name input receives the path.
	a.nameInput.SetValue(m3u)
	cmd = a.handleNameInputAction(actionCommitName, runeMsg(""))
	if cmd == nil {
		t.Fatal("commit returned nil command")
	}
	a.Update(cmd())
	if a.inputMode != playlistInputNone {
		t.Fatalf("inputMode after commit = %v", a.inputMode)
	}
	if !strings.Contains(a.statusMsg, "Imported 2 tracks into Road Mix") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	if got := a.currentPlaylist().Name; got != "Road Mix" {
		t.Fatalf("cursor on %q, want Road Mix", got)
	}
	pls, _ := st.GetPlaylists()
	var id string
	for _, p := range pls {
		if p.Name == "Road Mix" {
			id = p.ID
		}
	}
	tracks, _ := st.GetPlaylistTracks(id)
	var ids []string
	for _, tr := range tracks {
		ids = append(ids, tr.ID)
	}
	if strings.Join(ids, ",") != "t2,t1" {
		t.Fatalf("imported tracks = %v, want [t2 t1]", ids)
	}
	// Importing the same file again suffixes the name.
	a.handlePlaylistListKey(runeMsg("b"))
	a.nameInput.SetValue(m3u)
	a.Update(a.handleNameInputAction(actionCommitName, runeMsg(""))())
	if !strings.Contains(a.statusMsg, "Road Mix (2)") {
		t.Fatalf("second import status = %q", a.statusMsg)
	}
}

func TestPlaylistImportRelativePaths(t *testing.T) {
	a, _, dir := importTestApp(t)
	m3u := filepath.Join(dir, "rel.m3u")
	if err := os.WriteFile(m3u, []byte("t3.mp3\nt2.mp3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.handlePlaylistListKey(runeMsg("b"))
	a.nameInput.SetValue(m3u)
	a.Update(a.handleNameInputAction(actionCommitName, runeMsg(""))())
	if !strings.Contains(a.statusMsg, "Imported 2 tracks into rel") {
		t.Fatalf("status = %q", a.statusMsg)
	}
}

func TestPlaylistImportFailureAndCancel(t *testing.T) {
	a, st, _ := importTestApp(t)
	a.handlePlaylistListKey(runeMsg("b"))
	a.nameInput.SetValue(filepath.Join(t.TempDir(), "missing.m3u"))
	a.Update(a.handleNameInputAction(actionCommitName, runeMsg(""))())
	if !strings.Contains(a.statusMsg, "Import failed") {
		t.Fatalf("status = %q, want import failed", a.statusMsg)
	}
	if len(a.playlists) != 1 { // only Favorites
		t.Fatalf("failure created a playlist: %d", len(a.playlists))
	}
	pls, _ := st.GetPlaylists()
	if len(pls) != 1 {
		t.Fatalf("store has %d playlists after failed import", len(pls))
	}
	// Cancel exits input mode without creating anything.
	a.handlePlaylistListKey(runeMsg("b"))
	a.handleNameInputAction(actionCancel, runeMsg(""))
	if a.inputMode != playlistInputNone {
		t.Fatalf("inputMode after cancel = %v", a.inputMode)
	}
	if a.nameInput.Value() != "" {
		t.Fatalf("input not cleared after cancel: %q", a.nameInput.Value())
	}
}

func TestPlaylistImportKeymapHelpAndReadme(t *testing.T) {
	a, _, _ := importTestApp(t)
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("b"), a); !ok || got != actionPlaylistImport {
		t.Fatalf("b in playlist list resolved to %q, want %s", got, actionPlaylistImport)
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Import playlist from M3U") {
		t.Fatal("README key table missing Import playlist from M3U")
	}
	b := testApp()
	b.activeTab = tabLocal
	if got, ok := registry.Resolve(b.activeScopes(), runeMsg("b"), b); !ok || got != actionChip {
		t.Fatalf("b in local tracks resolved to %q, want %s", got, actionChip)
	}
}
