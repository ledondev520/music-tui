package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func TestParseArgsDryRunSyncBackup(t *testing.T) {
	var out, errOut bytes.Buffer
	accept := [][]string{
		{"--sync", "--dry-run"},
		{"--dry-run", "--sync", "/music"},
		{"--export-backup", "/tmp/snap.db", "--dry-run"},
		{"--import-backup", "/tmp/snap.db", "--dry-run"},
	}
	for _, args := range accept {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || !cli.dryRun {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--sync-json", "--dry-run"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunDryRunSyncBackupPreviewsDoNotWrite(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "sync.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	dir := t.TempDir()
	// One new audio file on disk, one stored track whose file is gone, one
	// stored track whose mtime changed.
	newPath := filepath.Join(dir, "new.mp3")
	if err := os.WriteFile(newPath, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	changedPath := filepath.Join(dir, "changed.mp3")
	if err := os.WriteFile(changedPath, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	gonePath := filepath.Join(dir, "gone.mp3")
	for _, tr := range []library.Track{
		{ID: "changed", Path: changedPath, Title: "Changed"},
		{ID: "gone", Path: gonePath, Title: "Gone"},
	} {
		if err := st.UpsertTrack(tr, 1); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	if code := runSync(st, dir, true, &out, &errOut); code != 0 || out.String() != "Would sync: 1 added, 1 updated, 1 removed\n" {
		t.Fatalf("sync preview code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	tracks, _ := st.AllTracks()
	if len(tracks) != 2 {
		t.Fatalf("sync dry-run changed tracks: %d", len(tracks))
	}
	out.Reset()
	errOut.Reset()
	if code := runSync(st, filepath.Join(dir, "nope"), true, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing dir code=%d stderr=%q", code, errOut.String())
	}

	// Export backup dry-run: preview only, existing destination rejected.
	backupDir := t.TempDir()
	backupPath := filepath.Join(backupDir, "snap.db")
	out.Reset()
	errOut.Reset()
	if code := runExportBackup(st, backupPath, true, &out, &errOut); code != 0 || out.String() != "Would back up database to "+backupPath+"\n" {
		t.Fatalf("export preview code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if _, err := os.Stat(backupPath); !os.IsNotExist(err) {
		t.Fatalf("export dry-run created %s", backupPath)
	}
	if code := runExportBackup(st, backupPath, false, &out, &errOut); code != 0 {
		t.Fatalf("real export code=%d err=%q", code, errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if code := runExportBackup(st, backupPath, true, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("existing backup code=%d err=%q", code, errOut.String())
	}

	// Import backup dry-run: validates and previews without replacing.
	dstPath := filepath.Join(t.TempDir(), "dst.db")
	out.Reset()
	errOut.Reset()
	if code := runImportBackup(dstPath, backupPath, true, &out, &errOut); code != 0 || out.String() != "Would restore database from "+backupPath+" (2 tracks)\n" {
		t.Fatalf("import preview code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if _, err := os.Stat(dstPath); !os.IsNotExist(err) {
		t.Fatalf("import dry-run created %s", dstPath)
	}
	out.Reset()
	errOut.Reset()
	if code := runImportBackup(dstPath, filepath.Join(backupDir, "missing.db"), true, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing backup code=%d err=%q", code, errOut.String())
	}
}
