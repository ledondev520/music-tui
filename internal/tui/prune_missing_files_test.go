package tui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func pruneMissingFilesApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	st := openActionTestStore(t)
	dir := t.TempDir()
	var tracks []library.Track
	for i, id := range []string{"a", "b", "c"} {
		p := filepath.Join(dir, id+".mp3")
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		tr := library.Track{ID: id, Path: p, Title: id}
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
		tracks = append(tracks, tr)
	}
	// Delete b on disk after ingestion.
	if err := os.Remove(tracks[1].Path); err != nil {
		t.Fatal(err)
	}
	a := testApp(tracks...)
	a.st = st
	a.W, a.H = 120, 30
	a.activeTab = tabLocal
	a.view = libraryViewTracks
	a.currentView = viewNormal
	return a, st
}

func TestLocalPruneMissingBinding(t *testing.T) {
	a, _ := pruneMissingFilesApp(t)
	if got, ok := registry.Resolve([]Scope{scopeLocalTracks, scopeTracklist, scopeGlobal}, runeMsg("X"), a); !ok || got != actionPruneMissing {
		t.Fatalf("X in local track list resolved to %q ok=%v, want %s", got, ok, actionPruneMissing)
	}
	// Queue and playlist scopes keep their own X bindings.
	if got, ok := registry.Resolve([]Scope{scopeOverlayQueue, scopeGlobal}, runeMsg("X"), a); !ok || got != actionQueuePrune {
		t.Fatalf("queue X resolved to %q, want %s", got, actionQueuePrune)
	}
}

func TestLocalPruneMissingRemovesTracks(t *testing.T) {
	SetLang(LangEN)
	defer SetLang(LangEN)
	a, st := pruneMissingFilesApp(t)
	cmd := a.handleKey(runeMsg("X"))
	if cmd == nil {
		t.Fatal("X in local track list returned nil command")
	}
	msg, ok := cmd().(scanDoneMsg)
	if !ok {
		t.Fatalf("X msg = %T, want scanDoneMsg", cmd())
	}
	if msg.statusMsg != "Removed 1 missing tracks" || len(msg.tracks) != 2 {
		t.Fatalf("msg = %+v, want 2 tracks + Removed 1 missing tracks", msg)
	}
	a.Update(msg)
	if len(a.tracks) != 2 {
		t.Fatalf("in-memory tracks = %d, want 2", len(a.tracks))
	}
	if a.statusMsg != "Removed 1 missing tracks" {
		t.Fatalf("status = %q", a.statusMsg)
	}
	all, err := st.AllTracks()
	if err != nil || len(all) != 2 {
		t.Fatalf("store tracks = %d err=%v, want 2", len(all), err)
	}
	for _, tr := range all {
		if tr.ID == "b" {
			t.Fatal("missing track b still in store")
		}
	}
	// Second press: nothing missing -> localized no-op status.
	msg2, ok := a.handleKey(runeMsg("X"))().(scanDoneMsg)
	if !ok || msg2.statusMsg != "No missing files" {
		t.Fatalf("second msg = %+v, want No missing files", msg2)
	}
	a.Update(msg2)
	if a.statusMsg != "No missing files" {
		t.Fatalf("second status = %q", a.statusMsg)
	}
}

func TestLocalPruneMissingStopsPrunedCurrentTrack(t *testing.T) {
	a, _ := pruneMissingFilesApp(t)
	missing := a.tracks[1]
	a.currentTrack = &missing
	a.isFavorite = true
	a.Update(a.handleKey(runeMsg("X"))())
	if a.currentTrack != nil {
		t.Fatalf("pruned playing track still current: %+v", a.currentTrack)
	}
}
