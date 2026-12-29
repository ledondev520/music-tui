package tui

import (
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/lonsty/music-tui/internal/store"
)

func TestCmdSyncLibraryReportsProgress(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	st, err := store.Open(filepath.Join(t.TempDir(), "sync.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	dir := t.TempDir()
	for _, name := range []string{"a.mp3", "b.mp3"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("placeholder audio"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	a := testApp()
	a.st = st
	a.musicDir = dir
	var msgs []tea.Msg
	a.scanSend = func(m tea.Msg) { msgs = append(msgs, m) }

	cmd := a.cmdSyncLibrary()
	if cmd == nil {
		t.Fatal("cmdSyncLibrary returned nil")
	}
	msg, ok := cmd().(scanDoneMsg)
	if !ok {
		t.Fatalf("sync command returned %T, want scanDoneMsg", msg)
	}
	if len(msgs) == 0 {
		t.Fatal("no scan progress messages were sent")
	}
	last, ok := msgs[len(msgs)-1].(scanProgressMsg)
	if !ok {
		t.Fatalf("last message = %T, want scanProgressMsg", msgs[len(msgs)-1])
	}
	if last.total != 2 || last.done != 2 {
		t.Fatalf("last progress = %d/%d, want 2/2", last.done, last.total)
	}
}

func TestCmdSyncLibraryWithoutSenderIsSafe(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	st, err := store.Open(filepath.Join(t.TempDir(), "sync.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.mp3"), []byte("placeholder"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := testApp()
	a.st = st
	a.musicDir = dir
	if msg, ok := a.cmdSyncLibrary()().(scanDoneMsg); !ok || msg.err != nil {
		t.Fatalf("sync without sender failed: %+v", msg)
	}
}
