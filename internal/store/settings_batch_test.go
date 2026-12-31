package store

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

func TestGetSettingsBatch(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	got, err := st.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings() error = %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("GetSettings() on empty db = %v, want empty", got)
	}

	if err := st.SetSettings(map[string]string{
		KeyVolume:         "0.8",
		KeyLanguage:       ValLanguageZH,
		KeyIconSet:        "emoji",
		KeyLastTrackID:    "track-1",
		KeyPlayMode:       "2",
		KeyRightPanelMode: "lyrics",
	}); err != nil {
		t.Fatalf("SetSettings: %v", err)
	}

	got, err = st.GetSettings(KeyVolume, KeyLanguage, "missing_key", KeyVolume, KeyIconSet)
	if err != nil {
		t.Fatalf("GetSettings(keys) error = %v", err)
	}
	want := map[string]string{
		KeyVolume:   "0.8",
		KeyLanguage: ValLanguageZH,
		KeyIconSet:  "emoji",
	}
	if len(got) != len(want) {
		t.Fatalf("GetSettings = %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("GetSettings[%q] = %q, want %q", k, got[k], v)
		}
	}
	if _, ok := got["missing_key"]; ok {
		t.Errorf("GetSettings included missing key %q", "missing_key")
	}
	if _, ok := got[KeyLastTrackID]; ok {
		t.Errorf("GetSettings returned unrequested key %q", KeyLastTrackID)
	}
}

func TestClearSettingsWithPrefix(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	pairs := map[string]string{
		KeyLyricsOffsetPrefix + "a": "500",
		KeyLyricsOffsetPrefix + "b": "-1000",
		"lyrics_offsetX":            "keep", // "_" must match literally
		KeyVolume:                   "0.8",
	}
	for k, v := range pairs {
		if err := st.SetSetting(k, v); err != nil {
			t.Fatal(err)
		}
	}
	n, err := st.ClearSettingsWithPrefix(KeyLyricsOffsetPrefix)
	if err != nil || n != 2 {
		t.Fatalf("ClearSettingsWithPrefix = (%d, %v), want (2, nil)", n, err)
	}
	got, err := st.GetSettings("lyrics_offsetX", KeyVolume, KeyLyricsOffsetPrefix+"a", KeyLyricsOffsetPrefix+"b")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got["lyrics_offsetX"] != "keep" || got[KeyVolume] != "0.8" {
		t.Fatalf("remaining settings = %v", got)
	}
	if n, err := st.ClearSettingsWithPrefix(KeyLyricsOffsetPrefix); err != nil || n != 0 {
		t.Fatalf("second clear = (%d, %v), want (0, nil)", n, err)
	}
	if _, err := st.ClearSettingsWithPrefix(""); err == nil {
		t.Fatal("empty prefix should fail")
	}
}

func TestVacuumIntoAndReplaceDatabase(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(filepath.Join(dir, "src.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	if err := st.UpsertTrack(library.Track{ID: "a", Path: "/m/a.mp3", Title: "A"}, 1); err != nil {
		t.Fatal(err)
	}
	if st.Path() == "" {
		t.Fatal("Store.Path is empty")
	}
	snap := filepath.Join(t.TempDir(), "nested", "snap.db")
	if err := st.VacuumInto(snap); err != nil {
		t.Fatalf("VacuumInto: %v", err)
	}
	if n, err := CheckBackupFile(snap); err != nil || n != 1 {
		t.Fatalf("CheckBackupFile = (%d, %v), want (1, nil)", n, err)
	}
	if err := st.VacuumInto(snap); err == nil {
		t.Fatal("VacuumInto overwrote an existing destination")
	}
	if _, err := CheckBackupFile(filepath.Join(dir, "missing.db")); err == nil {
		t.Fatal("CheckBackupFile accepted a missing file")
	}
	if _, err := CheckBackupFile(t.TempDir()); err == nil {
		t.Fatal("CheckBackupFile accepted a directory")
	}
	// A valid SQLite database without music-tui tables is rejected.
	other, err := sql.Open("sqlite3", filepath.Join(dir, "other.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := other.Exec(`CREATE TABLE foo(x INTEGER)`); err != nil {
		t.Fatal(err)
	}
	_ = other.Close()
	if _, err := CheckBackupFile(filepath.Join(dir, "other.db")); err == nil {
		t.Fatal("CheckBackupFile accepted a foreign database")
	}
	// Replace an existing database (with WAL files from an open connection).
	target := filepath.Join(dir, "target.db")
	dst, err := Open(target)
	if err != nil {
		t.Fatal(err)
	}
	if err := dst.UpsertTrack(library.Track{ID: "old", Path: "/m/old.mp3", Title: "Old"}, 1); err != nil {
		t.Fatal(err)
	}
	_ = dst.Close()
	if err := ReplaceDatabase(target, snap); err != nil {
		t.Fatalf("ReplaceDatabase: %v", err)
	}
	reopened, err := Open(target)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = reopened.Close() }()
	all, err := reopened.AllTracks()
	if err != nil || len(all) != 1 || all[0].ID != "a" {
		t.Fatalf("replaced tracks = %+v, %v", all, err)
	}
}

func TestAllSettingsAndDeleteSettings(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "settings.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	got, err := st.AllSettings()
	if err != nil || len(got) != 0 {
		t.Fatalf("AllSettings on empty = (%v, %v), want empty map", got, err)
	}
	if err := st.SetSettings(map[string]string{"volume": "0.8", "language": "zh", "sort_order": "title"}); err != nil {
		t.Fatal(err)
	}
	got, err = st.AllSettings()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got["volume"] != "0.8" || got["language"] != "zh" || got["sort_order"] != "title" {
		t.Fatalf("AllSettings = %v", got)
	}
	// Empty and blank input delete nothing.
	if n, err := st.DeleteSettings(); err != nil || n != 0 {
		t.Fatalf("DeleteSettings() = (%d, %v)", n, err)
	}
	if n, err := st.DeleteSettings("", "   "); err != nil || n != 0 {
		t.Fatalf("DeleteSettings(blank) = (%d, %v)", n, err)
	}
	// Duplicates and unknown keys do not count; existing keys are removed.
	n, err := st.DeleteSettings("volume", "missing", "volume", "", "language")
	if err != nil || n != 2 {
		t.Fatalf("DeleteSettings = (%d, %v), want (2, nil)", n, err)
	}
	got, err = st.AllSettings()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got["sort_order"] != "title" {
		t.Fatalf("after delete = %v, want only sort_order", got)
	}
}

func TestSettingsWithPrefix(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "prefix.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if _, err := st.SettingsWithPrefix(""); err == nil {
		t.Fatal("empty prefix must error")
	}
	if got, err := st.SettingsWithPrefix("lyrics_offset."); err != nil || len(got) != 0 {
		t.Fatalf("empty result = (%v, %v)", got, err)
	}
	if err := st.SetSettings(map[string]string{
		"lyrics_offset.a": "1500",
		"lyrics_offset.b": "-500",
		"lyrics_offsetX":  "1",
		"other":           "2",
		"weird_%_k":       "3",
		"weird_axk":       "4",
	}); err != nil {
		t.Fatal(err)
	}
	got, err := st.SettingsWithPrefix("lyrics_offset.")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got["lyrics_offset.a"] != "1500" || got["lyrics_offset.b"] != "-500" {
		t.Fatalf("prefix result = %v", got)
	}
	// LIKE wildcards in the prefix are literal: "weird_%_" matches only
	// "weird_%_k" (the "_" and "%" must not act as wildcards).
	got, err = st.SettingsWithPrefix("weird_%_")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got["weird_%_k"] != "3" {
		t.Fatalf("escaped prefix result = %v", got)
	}
}

func TestStoreIntegrityCheckHealthy(t *testing.T) {
	st := openTestStore(t)
	if err := st.UpsertTrack(library.Track{ID: "a", Path: "/m/a.mp3", Title: "A"}, 1); err != nil {
		t.Fatal(err)
	}
	msgs, err := st.IntegrityCheck()
	if err != nil {
		t.Fatalf("IntegrityCheck: %v", err)
	}
	if len(msgs) != 0 {
		t.Fatalf("healthy database reported problems: %v", msgs)
	}
}
