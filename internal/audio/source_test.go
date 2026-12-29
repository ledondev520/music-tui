package audio

import (
	"context"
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
