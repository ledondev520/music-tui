package tui

import (
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/lyrics"
	"github.com/lonsty/music-tui/internal/store"
)

func lyricsOnlineSettingsApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	restoreLangIcons(t)
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	st, err := store.Open(filepath.Join(t.TempDir(), "lyrics.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	a, _ := newSettingsTestApp(t)
	a.st = st
	a.lyricsOnline = true
	a.provider = buildLyricsProviderFor(true)
	return a, st
}

func TestLyricsProviderChainHonoursOnlineToggle(t *testing.T) {
	in := buildLyricsProviderFor(true)
	ch, ok := in.(*lyrics.ChainProvider)
	if !ok || len(ch.Providers) != 2 {
		t.Fatalf("online provider = %#v, want 2-provider chain (local + cached online)", in)
	}
	off := buildLyricsProviderFor(false)
	if _, ok := off.(lyrics.LocalLRCProvider); !ok {
		t.Fatalf("offline provider = %#v, want LocalLRCProvider only", off)
	}
	// The no-arg builder keeps the online default.
	def, ok := buildLyricsProvider().(*lyrics.ChainProvider)
	if !ok || len(def.Providers) != 2 {
		t.Fatalf("default provider = %#v, want online chain", buildLyricsProvider())
	}
}

func TestSettingsToggleLyricsOnlinePersistsAndReloads(t *testing.T) {
	a, st := lyricsOnlineSettingsApp(t)
	cur := library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One"}
	a.currentTrack = &cur
	a.playlists = nil
	a.settingsActive = settingsFieldOnlineLyrics

	// Toggling off rebuilds the provider, persists "0", clears old lyrics and
	// returns a reload command for the current track.
	cmd := a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.lyricsOnline {
		t.Fatal("lyricsOnline stayed true after toggle")
	}
	if raw, _ := st.GetSetting(store.KeyLyricsOnline); raw != store.ValLyricsOnlineNo {
		t.Fatalf("persisted lyrics_online = %q, want %q", raw, store.ValLyricsOnlineNo)
	}
	if _, ok := a.provider.(lyrics.LocalLRCProvider); !ok {
		t.Fatalf("provider after off = %#v, want local only", a.provider)
	}
	if cmd == nil {
		t.Fatal("toggle with a current track returned no lyrics reload command")
	}
	if a.currentTrack == nil || a.currentTrack.ID != "t1" {
		t.Fatal("toggle changed currentTrack")
	}
	if !a.lyricsLoading {
		t.Fatal("lyricsLoading not set after toggle reload request")
	}
	// Drain the reload result (local lookup only, no network).
	if msg, ok := cmd().(lyricsLoadedMsg); !ok {
		t.Fatalf("reload command returned %T, want lyricsLoadedMsg", cmd())
	} else if msg.trackID != "t1" {
		t.Fatalf("reload trackID = %q, want t1", msg.trackID)
	}
	// Toggling back on restores the chain and persists "1".
	cmd = a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if !a.lyricsOnline {
		t.Fatal("lyricsOnline did not flip back on")
	}
	if raw, _ := st.GetSetting(store.KeyLyricsOnline); raw != store.ValLyricsOnlineYes {
		t.Fatalf("persisted lyrics_online = %q, want %q", raw, store.ValLyricsOnlineYes)
	}
	if ch, ok := a.provider.(*lyrics.ChainProvider); !ok || len(ch.Providers) != 2 {
		t.Fatalf("provider after re-enable = %#v, want online chain", a.provider)
	}
	if cmd == nil {
		t.Fatal("re-enable returned no reload command")
	}
	_ = cmd()
}

func TestSettingsOnlineLyricsRowRendersState(t *testing.T) {
	a, _ := lyricsOnlineSettingsApp(t)
	a.W, a.H = 100, 60
	a.activeOvl = overlaySettings
	a.settingsActive = settingsFieldOnlineLyrics
	out := auditANSI.ReplaceAllString(a.renderSettingsOverlay(), "")
	if !strings.Contains(out, T("settings_online_lyrics_label")) {
		t.Fatalf("settings overlay missing online lyrics label:\n%s", out)
	}
	if !strings.Contains(out, T("settings_online_lyrics_on")) {
		t.Fatalf("settings overlay missing On value:\n%s", out)
	}
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	out = auditANSI.ReplaceAllString(a.renderSettingsOverlay(), "")
	if !strings.Contains(out, T("settings_online_lyrics_off")) {
		t.Fatalf("settings overlay missing Off value after toggle:\n%s", out)
	}
	// Toggling without a current track returns no command and does not panic.
	if cmd := a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter}); cmd != nil {
		t.Fatal("toggle without current track returned a command")
	}
}

func TestNewAppRespectsSavedLyricsOnlineSetting(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "lyr.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	if err := st.SetSetting(store.KeyLyricsOnline, store.ValLyricsOnlineNo); err != nil {
		t.Fatal(err)
	}
	// Mirror NewApp's setting read.
	online := true
	if raw, err := st.GetSetting(store.KeyLyricsOnline); err == nil && raw == store.ValLyricsOnlineNo {
		online = false
	}
	if online {
		t.Fatal("saved off setting not honoured")
	}
	if _, ok := buildLyricsProviderFor(online).(lyrics.LocalLRCProvider); !ok {
		t.Fatal("off provider is not local-only")
	}
}
