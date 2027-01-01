package tui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func openSettingsStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestRestorePreferencesDefaults(t *testing.T) {
	prefs := restorePreferences(nil)
	if prefs.tab != tabLocal {
		t.Errorf("tab = %v, want tabLocal", prefs.tab)
	}
	if prefs.depth != playlistDepthList || prefs.listCursor != 0 || prefs.trackCursor != 0 || prefs.playlistID != "" {
		t.Errorf("playlist prefs = %+v, want zero defaults", prefs)
	}
	if prefs.formatPref != formatPrefAll || prefs.rightCollapsed || prefs.rightMode != rightPanelPlayer {
		t.Errorf("display prefs = %+v, want defaults", prefs)
	}

	empty := restorePreferences(openSettingsStore(t))
	if empty.tab != prefs.tab || empty.formatPref != prefs.formatPref || empty.sortOrder != prefs.sortOrder ||
		empty.rightCollapsed != prefs.rightCollapsed || empty.rightMode != prefs.rightMode ||
		empty.depth != prefs.depth || empty.listCursor != prefs.listCursor || empty.trackCursor != prefs.trackCursor ||
		empty.playlistID != prefs.playlistID || empty.localCursor != prefs.localCursor || len(empty.searchHistory) != 0 {
		t.Errorf("empty store prefs = %+v, want %+v", empty, prefs)
	}
}

func TestRestorePreferencesValues(t *testing.T) {
	st := openSettingsStore(t)
	if err := st.SetSettings(map[string]string{
		store.KeyFormatPreference:    formatPrefKey(formatPrefLosslessFirst),
		store.KeyRightCollapsed:      store.ValRightCollapsed,
		store.KeyRightPanelMode:      "lyrics",
		store.KeyLastActiveTab:       "0",
		store.KeyPlaylistDepth:       "tracks",
		store.KeyPlaylistCursor:      "2",
		store.KeyPlaylistTrackCursor: "5",
		store.KeyPlaylistID:          "pl-1",
	}); err != nil {
		t.Fatal(err)
	}
	prefs := restorePreferences(st)
	if prefs.formatPref != formatPrefLosslessFirst {
		t.Errorf("formatPref = %v", prefs.formatPref)
	}
	if !prefs.rightCollapsed || prefs.rightMode != rightPanelLyrics {
		t.Errorf("right panel prefs = %+v", prefs)
	}
	if prefs.tab != tabPlaylist {
		t.Errorf("tab = %v, want tabPlaylist", prefs.tab)
	}
	if prefs.depth != playlistDepthTracks || prefs.listCursor != 2 || prefs.trackCursor != 5 || prefs.playlistID != "pl-1" {
		t.Errorf("playlist prefs = %+v", prefs)
	}
}

func TestRestorePreferencesInvalidValuesFallBack(t *testing.T) {
	st := openSettingsStore(t)
	if err := st.SetSettings(map[string]string{
		store.KeyFormatPreference:    "unknown-format",
		store.KeyLastActiveTab:       "99",
		store.KeyPlaylistDepth:       "tracks",
		store.KeyPlaylistCursor:      "-3",
		store.KeyPlaylistTrackCursor: "abc",
	}); err != nil {
		t.Fatal(err)
	}
	prefs := restorePreferences(st)
	if prefs.formatPref != formatPrefAll {
		t.Errorf("formatPref = %v, want default all", prefs.formatPref)
	}
	if prefs.tab != tabLocal {
		t.Errorf("tab = %v, want tabLocal for out-of-range tab", prefs.tab)
	}
	// Playlist depth only restores when the last tab was Playlists.
	if prefs.depth != playlistDepthList || prefs.listCursor != 0 || prefs.trackCursor != 0 {
		t.Errorf("playlist prefs = %+v, want defaults when tab is Local", prefs)
	}
}

func TestRestorePreferencesPlaylistListDepth(t *testing.T) {
	st := openSettingsStore(t)
	if err := st.SetSettings(map[string]string{
		store.KeyLastActiveTab:       "0",
		store.KeyPlaylistDepth:       "list",
		store.KeyPlaylistCursor:      "4",
		store.KeyPlaylistTrackCursor: "9",
	}); err != nil {
		t.Fatal(err)
	}
	prefs := restorePreferences(st)
	if prefs.tab != tabPlaylist || prefs.depth != playlistDepthList {
		t.Fatalf("tab/depth = %v/%v, want playlist/list", prefs.tab, prefs.depth)
	}
	if prefs.listCursor != 4 {
		t.Errorf("listCursor = %d, want 4", prefs.listCursor)
	}
	if prefs.trackCursor != 0 {
		t.Errorf("trackCursor = %d, want 0 at list depth", prefs.trackCursor)
	}
}

func TestRestorePreferencesPlaylistMalformedCursors(t *testing.T) {
	st := openSettingsStore(t)
	if err := st.SetSettings(map[string]string{
		store.KeyLastActiveTab:       "0",
		store.KeyPlaylistDepth:       "tracks",
		store.KeyPlaylistCursor:      "oops",
		store.KeyPlaylistTrackCursor: "-1",
	}); err != nil {
		t.Fatal(err)
	}
	prefs := restorePreferences(st)
	if prefs.depth != playlistDepthTracks {
		t.Errorf("depth = %v, want tracks", prefs.depth)
	}
	if prefs.listCursor != 0 || prefs.trackCursor != 0 {
		t.Errorf("cursors = %d/%d, want 0/0 on malformed values", prefs.listCursor, prefs.trackCursor)
	}
}

func TestApplyGlobalPrefs(t *testing.T) {
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() {
		SetLang(oldLang)
		setIconSet(oldIcons)
	})
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)

	applyGlobalPrefs(nil)
	if ActiveLang() != LangEN {
		t.Error("applyGlobalPrefs(nil) changed language")
	}

	st := openSettingsStore(t)
	if err := st.SetSettings(map[string]string{
		store.KeyLanguage: store.ValLanguageZH,
		store.KeyIconSet:  iconSetKey(iconSetEmoji),
	}); err != nil {
		t.Fatal(err)
	}
	applyGlobalPrefs(st)
	if ActiveLang() != LangZH {
		t.Errorf("language = %v, want ZH", ActiveLang())
	}
	if ActiveIconSet() != iconSetEmoji {
		t.Errorf("icon set = %v, want emoji", ActiveIconSet())
	}
}

func newSeedApp(t *testing.T) *App {
	t.Helper()
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() {
		SetLang(oldLang)
		setIconSet(oldIcons)
	})
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	return &App{
		mqTitle:  NewMarquee("", marqueeSep),
		mqMeta:   NewMarquee("", marqueeSep),
		mqArtist: NewMarquee("", marqueeSep),
		mqAlbum:  NewMarquee("", marqueeSep),
		mqRow:    NewMarquee("", marqueeSep),
		mqPlRow:  NewMarquee("", marqueeSep),
	}
}

func TestSeedLibraryTracksEmpty(t *testing.T) {
	a := newSeedApp(t)
	a.seedLibraryTracks(nil, nil)
	if a.statusMsg != T("no_tracks_hint") {
		t.Errorf("statusMsg = %q, want no-tracks hint", a.statusMsg)
	}
	if len(a.tracks) != 0 {
		t.Errorf("tracks = %d, want 0", len(a.tracks))
	}
}

func TestSeedLibraryTracksSortsAndSelectsSessionTrack(t *testing.T) {
	a := newSeedApp(t)
	tracks := []library.Track{
		{ID: "b", Path: "/b.mp3", Title: "B", Artist: "A", Album: "Same", TrackNumber: "2", Year: "2000"},
		{ID: "a", Path: "/a.mp3", Title: "A", Artist: "A", Album: "Same", TrackNumber: "1", Year: "2000"},
	}
	a.seedLibraryTracks(tracks, &SessionState{LastTrackID: "b"})
	if len(a.tracks) != 2 || a.tracks[0].ID != "a" || a.tracks[1].ID != "b" {
		t.Fatalf("tracks order = %+v, want a then b", a.tracks)
	}
	if a.currentTrack == nil || a.currentTrack.ID != "b" {
		t.Fatalf("currentTrack = %v, want b", a.currentTrack)
	}
	if a.cursorPos != 1 {
		t.Errorf("cursorPos = %d, want 1 (position of b)", a.cursorPos)
	}
	if a.mqTitle.text != "B" {
		t.Errorf("mqTitle text = %q, want B", a.mqTitle.text)
	}
}

func TestSeedLibraryTracksUnknownSessionTrack(t *testing.T) {
	a := newSeedApp(t)
	tracks := []library.Track{{ID: "a", Path: "/a.mp3", Title: "A"}}
	a.seedLibraryTracks(tracks, &SessionState{LastTrackID: "missing"})
	if a.currentTrack != nil {
		t.Errorf("currentTrack = %v, want nil for missing ID", a.currentTrack)
	}
	if a.mqRow.text == "" {
		t.Error("mqRow was not initialised for the cursor row")
	}
}

func TestNewAppWithoutPlayer(t *testing.T) {
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() {
		SetLang(oldLang)
		setIconSet(oldIcons)
	})
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)

	st := openSettingsStore(t)
	if err := st.SetSettings(map[string]string{
		store.KeyLanguage:         store.ValLanguageZH,
		store.KeyIconSet:          iconSetKey(iconSetEmoji),
		store.KeyFormatPreference: formatPrefKey(formatPrefLosslessOnly),
		store.KeyRightCollapsed:   store.ValRightCollapsed,
		store.KeyRightPanelMode:   "lyrics",
		store.KeyLastActiveTab:    "0",
	}); err != nil {
		t.Fatal(err)
	}

	tracks := []library.Track{
		{ID: "t1", Path: "/music/t1.mp3", Title: "One"},
	}
	sess := &SessionState{
		LastTrackID:  "t1",
		Volume:       1.5,
		PlayMode:     int(playModeSingle),
		RetroIdx:     3,
		Chip8Options: "--sf2 gameboy",
	}

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("NewApp panicked with nil player: %v", r)
		}
	}()
	a := NewApp(nil, st, "/music", tracks, sess)

	if ActiveLang() != LangZH || ActiveIconSet() != iconSetEmoji {
		t.Fatalf("global prefs not restored: lang=%v icons=%v", ActiveLang(), ActiveIconSet())
	}
	if a.formatPref != formatPrefLosslessOnly || !a.rightCollapsed || a.rightMode != rightPanelLyrics {
		t.Fatalf("view prefs not restored: pref=%v collapsed=%v mode=%v", a.formatPref, a.rightCollapsed, a.rightMode)
	}
	if a.volume != 1.5 || a.playMode != playModeSingle || a.retroIdx != 3 || a.chip8Options != "--sf2 gameboy" {
		t.Fatalf("session playback = vol %v mode %v retro %d opts %q", a.volume, a.playMode, a.retroIdx, a.chip8Options)
	}
	if a.currentTrack == nil || a.currentTrack.ID != "t1" {
		t.Fatalf("currentTrack = %v, want seeded t1", a.currentTrack)
	}
	if a.tmpDir == "" {
		t.Fatal("tmpDir not created")
	}
	tmpDir := a.tmpDir
	if pls, err := st.GetPlaylists(); err != nil || len(pls) == 0 || pls[0].ID != store.FavoritesPlaylistID {
		t.Fatalf("favorites playlist missing: %+v err=%v", pls, err)
	}
	a.WithProgram(nil) // must not panic with nil player

	a.Cleanup()
	if _, err := filepath.Glob(filepath.Join(tmpDir, "*")); err != nil {
		t.Fatalf("tmp dir check: %v", err)
	}
	if _, err := os.Stat(tmpDir); !os.IsNotExist(err) {
		t.Fatalf("tmpDir %q still exists after Cleanup", tmpDir)
	}
}

func TestNewAppEmptyLibraryShowsHint(t *testing.T) {
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() {
		SetLang(oldLang)
		setIconSet(oldIcons)
	})
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)

	a := NewApp(nil, nil, "/music", nil, nil)
	if a.statusMsg != T("no_tracks_hint") {
		t.Fatalf("statusMsg = %q, want no-tracks hint", a.statusMsg)
	}
	a.Cleanup()
}

func TestRestorePreferencesLocalCursor(t *testing.T) {
	st := openSettingsStore(t)
	if err := st.SetSetting(store.KeyLocalCursor, "7"); err != nil {
		t.Fatal(err)
	}
	if prefs := restorePreferences(st); prefs.localCursor != 7 {
		t.Fatalf("localCursor = %d, want 7", prefs.localCursor)
	}
	if err := st.SetSetting(store.KeyLocalCursor, "-2"); err != nil {
		t.Fatal(err)
	}
	if prefs := restorePreferences(st); prefs.localCursor != 0 {
		t.Fatalf("negative localCursor = %d, want 0", prefs.localCursor)
	}
	if err := st.SetSetting(store.KeyLocalCursor, "abc"); err != nil {
		t.Fatal(err)
	}
	if prefs := restorePreferences(st); prefs.localCursor != 0 {
		t.Fatalf("invalid localCursor = %d, want 0", prefs.localCursor)
	}
}

func TestSeedLibraryTracksRestoresLocalCursor(t *testing.T) {
	a := newSeedApp(t)
	tracks := []library.Track{
		{ID: "a", Path: "/a.mp3", Title: "A"},
		{ID: "b", Path: "/b.mp3", Title: "B"},
		{ID: "c", Path: "/c.mp3", Title: "C"},
		{ID: "d", Path: "/d.mp3", Title: "D"},
	}
	a.restoreLocalCursor = 2
	a.seedLibraryTracks(append([]library.Track(nil), tracks...), nil)
	if a.cursorPos != 2 {
		t.Fatalf("cursorPos = %d, want 2", a.cursorPos)
	}

	// Out-of-range cursor is clamped to the last row.
	b := newSeedApp(t)
	b.restoreLocalCursor = 99
	b.seedLibraryTracks(append([]library.Track(nil), tracks...), nil)
	if b.cursorPos != 3 {
		t.Fatalf("clamped cursorPos = %d, want 3", b.cursorPos)
	}

	// A visible session track takes priority over the saved cursor.
	c := newSeedApp(t)
	c.restoreLocalCursor = 0
	c.seedLibraryTracks(append([]library.Track(nil), tracks...), &SessionState{LastTrackID: "b"})
	if c.cursorPos != 1 {
		t.Fatalf("session track cursorPos = %d, want 1", c.cursorPos)
	}
}

func TestSaveSessionPersistsLocalCursor(t *testing.T) {
	st := openSettingsStore(t)
	a := &App{st: st}
	a.cursorPos = 42
	a.saveSession()
	got, err := st.GetSetting(store.KeyLocalCursor)
	if err != nil {
		t.Fatal(err)
	}
	if got != "42" {
		t.Fatalf("persisted local_cursor = %q, want 42", got)
	}
}

func TestNewAppRestoresMutedVolumeAndSentinel(t *testing.T) {
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() {
		SetLang(oldLang)
		setIconSet(oldIcons)
	})
	a := NewApp(nil, nil, "/music", nil, &SessionState{Volume: 0})
	if a.volume != 0 {
		t.Fatalf("muted volume = %v, want 0", a.volume)
	}
	a.Cleanup()

	b := NewApp(nil, nil, "/music", nil, &SessionState{Volume: -1})
	if b.volume != 1.0 {
		t.Fatalf("unsaved volume = %v, want 1.0 default", b.volume)
	}
	b.Cleanup()
}

func TestNewAppClampsOutOfRangePlayModeAndRetro(t *testing.T) {
	a := NewApp(nil, nil, "", nil, &SessionState{PlayMode: 99, RetroIdx: -3})
	if a.playMode != playModeSequential {
		t.Fatalf("playMode = %v, want sequential", a.playMode)
	}
	if a.retroIdx != 0 {
		t.Fatalf("retroIdx = %d, want 0", a.retroIdx)
	}
	if got := retroLabel(a.retroIdx); got != "off" {
		t.Fatalf("retroLabel = %q, want off", got)
	}

	b := NewApp(nil, nil, "", nil, &SessionState{PlayMode: -1, RetroIdx: 42})
	if b.playMode != playModeSequential || b.retroIdx != 0 {
		t.Fatalf("negative/large values: mode=%v retro=%d, want defaults", b.playMode, b.retroIdx)
	}

	// Valid values are preserved.
	c := NewApp(nil, nil, "", nil, &SessionState{PlayMode: int(playModeRandom), RetroIdx: 3})
	if c.playMode != playModeRandom || c.retroIdx != 3 {
		t.Fatalf("valid values changed: mode=%v retro=%d", c.playMode, c.retroIdx)
	}
}
