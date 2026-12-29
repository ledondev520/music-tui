package audio

import (
	"bytes"
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalSourceOpenUnsupportedExtension(t *testing.T) {
	src := LocalSource{Path: "/tmp/song.xyz"}
	streamer, _, err := src.Open(context.Background())
	if err == nil {
		t.Fatal("expected error for unsupported extension")
	}
	if streamer != nil {
		t.Errorf("streamer = %v, want nil", streamer)
	}
	if !strings.Contains(err.Error(), "unsupported audio format") {
		t.Errorf("error = %q, want unsupported audio format", err)
	}
}

func TestLocalSourceOpenMissingFile(t *testing.T) {
	src := LocalSource{Path: filepath.Join(t.TempDir(), "missing.mp3")}
	streamer, _, err := src.Open(context.Background())
	if err == nil {
		t.Fatal("expected error for missing file")
	}
	if streamer != nil {
		t.Errorf("streamer = %v, want nil", streamer)
	}
	if !strings.Contains(err.Error(), "open") {
		t.Errorf("error = %q, want open context", err)
	}
}

func TestLocalSourceOpenCorruptFile(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"bad.mp3", "bad.flac", "bad.wav", "bad.ogg"} {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte("not audio data"), 0o644); err != nil {
			t.Fatalf("write fixture: %v", err)
		}
		src := LocalSource{Path: p}
		streamer, _, err := src.Open(context.Background())
		if err == nil {
			t.Errorf("%s: expected decode error", name)
			if streamer != nil {
				_ = streamer.Close()
			}
			continue
		}
		if streamer != nil {
			t.Errorf("%s: streamer = %v, want nil on error", name, streamer)
		}
		if !strings.Contains(err.Error(), "decode") {
			t.Errorf("%s: error = %q, want decode context", name, err)
		}
	}
}

func TestLocalSourceOpenIsCaseInsensitiveExtension(t *testing.T) {
	p := filepath.Join(t.TempDir(), "bad.MP3")
	if err := os.WriteFile(p, []byte("not audio"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	src := LocalSource{Path: p}
	_, _, err := src.Open(context.Background())
	if err == nil {
		t.Fatal("expected decode error for upper-case extension")
	}
	if strings.Contains(err.Error(), "unsupported") {
		t.Errorf("upper-case extension should dispatch to decoder; got %v", err)
	}
}

// writeTestWAV writes a minimal valid 16-bit mono PCM WAV file.
func writeTestWAV(t *testing.T, path string, samples, sampleRate int) {
	t.Helper()
	const (
		channels   = 1
		bitsPer    = 16
		blockAlign = channels * bitsPer / 8
	)
	dataSize := samples * blockAlign
	var b bytes.Buffer
	b.WriteString("RIFF")
	_ = binary.Write(&b, binary.LittleEndian, uint32(36+dataSize))
	b.WriteString("WAVE")
	b.WriteString("fmt ")
	_ = binary.Write(&b, binary.LittleEndian, uint32(16))
	_ = binary.Write(&b, binary.LittleEndian, uint16(1))
	_ = binary.Write(&b, binary.LittleEndian, uint16(channels))
	_ = binary.Write(&b, binary.LittleEndian, uint32(sampleRate))
	_ = binary.Write(&b, binary.LittleEndian, uint32(sampleRate*blockAlign))
	_ = binary.Write(&b, binary.LittleEndian, uint16(blockAlign))
	_ = binary.Write(&b, binary.LittleEndian, uint16(bitsPer))
	b.WriteString("data")
	_ = binary.Write(&b, binary.LittleEndian, uint32(dataSize))
	for i := 0; i < samples; i++ {
		_ = binary.Write(&b, binary.LittleEndian, int16(0))
	}
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatalf("write wav: %v", err)
	}
}

func TestLocalSourceOpenValidWAV(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"tone.wav", "tone.wave"} {
		p := filepath.Join(dir, name)
		writeTestWAV(t, p, 4410, 44100)

		src := LocalSource{Path: p}
		streamer, format, err := src.Open(context.Background())
		if err != nil {
			t.Fatalf("%s: Open: %v", name, err)
		}
		if streamer == nil {
			t.Fatalf("%s: streamer is nil", name)
		}
		if format.SampleRate != 44100 {
			t.Errorf("%s: SampleRate = %v, want 44100", name, format.SampleRate)
		}
		if format.NumChannels != 1 {
			t.Errorf("%s: NumChannels = %d, want 1", name, format.NumChannels)
		}
		if streamer.Len() != 4410 {
			t.Errorf("%s: Len = %d, want 4410", name, streamer.Len())
		}
		if err := streamer.Seek(2205); err != nil {
			t.Errorf("%s: Seek: %v", name, err)
		}
		if pos := streamer.Position(); pos != 2205 {
			t.Errorf("%s: Position after seek = %d, want 2205", name, pos)
		}
		if err := streamer.Close(); err != nil {
			t.Errorf("%s: Close: %v", name, err)
		}
	}
}
