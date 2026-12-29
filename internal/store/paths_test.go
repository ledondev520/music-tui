package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

func TestDataDirExplicitXDG(t *testing.T) {
	base := t.TempDir()
	t.Setenv("XDG_DATA_HOME", base)
	dir, err := DataDir()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(base, "music-tui")
	if dir != want {
		t.Fatalf("DataDir = %q, want %q", dir, want)
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		t.Fatalf("DataDir was not created: %v", err)
	}
}

func TestDataDirFallsBackToHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("HOME", home)
	dir, err := DataDir()
	if err != nil {
		t.Skipf("os.UserHomeDir unsupported in this environment: %v", err)
	}
	want := filepath.Join(home, ".local", "share", "music-tui")
	if dir != want {
		t.Fatalf("DataDir = %q, want %q", dir, want)
	}
}

func TestCacheDirsExplicitXDG(t *testing.T) {
	base := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", base)
	covers, err := CoverCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(base, "music-tui", "covers"); covers != want {
		t.Fatalf("CoverCacheDir = %q, want %q", covers, want)
	}
	lyricsDir, err := LyricsCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(base, "music-tui", "lyrics"); lyricsDir != want {
		t.Fatalf("LyricsCacheDir = %q, want %q", lyricsDir, want)
	}
	if info, err := os.Stat(lyricsDir); err != nil || !info.IsDir() {
		t.Fatalf("LyricsCacheDir was not created: %v", err)
	}
}

func TestCacheDirsFallBackToHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", "")
	t.Setenv("HOME", home)
	covers, err := CoverCacheDir()
	if err != nil {
		t.Skipf("os.UserHomeDir unsupported: %v", err)
	}
	if want := filepath.Join(home, ".cache", "music-tui", "covers"); covers != want {
		t.Fatalf("CoverCacheDir = %q, want %q", covers, want)
	}
	lyricsDir, err := LyricsCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, ".cache", "music-tui", "lyrics"); lyricsDir != want {
		t.Fatalf("LyricsCacheDir = %q, want %q", lyricsDir, want)
	}
}

func TestTrackIDStableHex(t *testing.T) {
	a := TrackID("/music/song.mp3")
	b := TrackID("/music/song.mp3")
	c := TrackID("/music/other.mp3")
	if len(a) != 16 {
		t.Fatalf("TrackID length = %d, want 16", len(a))
	}
	if strings.Trim(a, "0123456789abcdef") != "" {
		t.Fatalf("TrackID = %q, want lowercase hex", a)
	}
	if a != b {
		t.Fatal("TrackID not deterministic")
	}
	if a == c {
		t.Fatal("different paths produced the same TrackID")
	}
}

func TestTrackMtimeRoundTripAndMissing(t *testing.T) {
	st := openTestStore(t)
	if got, err := st.TrackMtime("/music/x.mp3"); err != nil || got != 0 {
		t.Fatalf("missing TrackMtime = %d, %v; want 0, nil", got, err)
	}
	if err := st.UpsertTrack(library.Track{ID: "x", Path: "/music/x.mp3", Title: "x"}, 1700000000); err != nil {
		t.Fatal(err)
	}
	if got, err := st.TrackMtime("/music/x.mp3"); err != nil || got != 1700000000 {
		t.Fatalf("TrackMtime = %d, %v; want 1700000000", got, err)
	}
}

func TestSetSettingsBatchRoundTrip(t *testing.T) {
	st := openTestStore(t)
	pairs := map[string]string{
		KeyVolume:      "1.25",
		KeyLanguage:    ValLanguageZH,
		KeyLastTrackID: "track-1",
	}
	if err := st.SetSettings(pairs); err != nil {
		t.Fatal(err)
	}
	for k, want := range pairs {
		got, err := st.GetSetting(k)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	// Overwrite and verify.
	if err := st.SetSettings(map[string]string{KeyVolume: "0.5"}); err != nil {
		t.Fatal(err)
	}
	if got, _ := st.GetSetting(KeyVolume); got != "0.5" {
		t.Fatalf("volume after overwrite = %q, want 0.5", got)
	}
}

func TestOpenDirectoryPathFails(t *testing.T) {
	dir := t.TempDir()
	if _, err := Open(dir); err == nil {
		t.Fatal("Open on a directory path should fail")
	}
}
