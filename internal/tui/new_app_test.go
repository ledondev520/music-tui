package tui

import (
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
	if empty != prefs {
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
