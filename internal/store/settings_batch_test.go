package store

import (
	"path/filepath"
	"testing"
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
