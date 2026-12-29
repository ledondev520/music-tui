package tui

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/lonsty/music-tui/internal/audio"
	"github.com/lonsty/music-tui/internal/library"
)

func TestCleanupCancelsChipContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	a := &App{PlaybackState: PlaybackState{currentTrack: &library.Track{ID: "t", Path: "/a.mp3"}},
		ChipState: ChipState{tmpDir: t.TempDir(), chipCtx: ctx, chipCancel: cancel}}
	a.Cleanup()
	select {
	case <-ctx.Done():
	default:
		t.Fatal("Cleanup did not cancel the chip context")
	}
}

func TestChipConversionFailureRemovesPartialOutput(t *testing.T) {
	oldCommand := chip8Command
	defer func() { chip8Command = oldCommand }()

	// A fake command that creates a partial output file then fails.
	script := filepath.Join(t.TempDir(), "fake-p2chip.sh")
	// args: <input> <output> --format mp3 ...
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf partial > \"$2\"\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	chip8Command = script

	tmpDir := t.TempDir()
	a := &App{
		PlaybackState: PlaybackState{currentTrack: &library.Track{ID: "t", Path: "/music/a.mp3"}},
		ChipState:     ChipState{tmpDir: tmpDir, chipCtx: context.Background()},
	}
	// A non-nil dummy player is required by cmdToggleChip; we only exercise the
	// conversion command path which fails before any crossfade.
	a.player = &audio.Player{}
	cmd := a.cmdToggleChip()
	if cmd == nil {
		t.Fatal("cmdToggleChip returned nil")
	}
	msg, ok := cmd().(chip8DoneMsg)
	if !ok || msg.err == nil {
		t.Fatalf("expected chip8DoneMsg error, got %#v", msg)
	}
	outPath := filepath.Join(tmpDir, chip8CacheKey("/music/a.mp3", "")+"."+chip8DefaultFormat)
	if _, err := os.Stat(outPath); !os.IsNotExist(err) {
		t.Fatalf("partial output %q still exists: %v", outPath, err)
	}
}
