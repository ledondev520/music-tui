package store

import (
	"bytes"
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

func writeReproWAV(t *testing.T, path string) {
	t.Helper()
	const samples, sampleRate, blockAlign = 8000, 8000, 2
	var b bytes.Buffer
	dataSize := samples * blockAlign
	b.WriteString("RIFF")
	_ = binary.Write(&b, binary.LittleEndian, uint32(36+dataSize))
	b.WriteString("WAVEfmt ")
	_ = binary.Write(&b, binary.LittleEndian, uint32(16))
	_ = binary.Write(&b, binary.LittleEndian, uint16(1))
	_ = binary.Write(&b, binary.LittleEndian, uint16(1))
	_ = binary.Write(&b, binary.LittleEndian, uint32(sampleRate))
	_ = binary.Write(&b, binary.LittleEndian, uint32(sampleRate*blockAlign))
	_ = binary.Write(&b, binary.LittleEndian, uint16(blockAlign))
	_ = binary.Write(&b, binary.LittleEndian, uint16(16))
	b.WriteString("data")
	_ = binary.Write(&b, binary.LittleEndian, uint32(dataSize))
	b.Write(make([]byte, dataSize))
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestReproRelativeMusicDirExportImportRoundTrip(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	if err := os.MkdirAll("music", 0o755); err != nil {
		t.Fatal(err)
	}
	writeReproWAV(t, filepath.Join("music", "song.wav"))
	st, err := Open(filepath.Join(root, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	added, _, _, err := SyncDir(context.Background(), "music", st, filepath.Join(root, "covers"), nil)
	if err != nil || added != 1 {
		t.Fatalf("SyncDir: added=%d err=%v", added, err)
	}
	tracks, err := st.AllTracks()
	if err != nil || len(tracks) != 1 {
		t.Fatalf("AllTracks: n=%d err=%v", len(tracks), err)
	}
	if !filepath.IsAbs(tracks[0].Path) {
		t.Fatalf("stored track path is not absolute: %q", tracks[0].Path)
	}
	exportPath := filepath.Join(root, "exports", "RoundTrip.m3u")
	if err := library.WriteM3U(exportPath, tracks); err != nil {
		t.Fatal(err)
	}
	paths, err := library.ParseM3U(exportPath)
	if err != nil {
		t.Fatal(err)
	}
	_, count, err := st.ImportPlaylist("RoundTrip reimport", paths)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("export -> import round trip lost the track: matched %d, want 1 (stored=%q resolved=%q)", count, tracks[0].Path, paths[0])
	}
}
