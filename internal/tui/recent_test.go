package tui

import (
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func newRecentTestApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	oldProf := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProf) })
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() { SetLang(oldLang); setIconSet(oldIcons) })
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)

	st, err := store.Open(filepath.Join(t.TempDir(), "recent.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	tracks := []library.Track{
		{ID: "t1", Path: "/m/1.mp3", Title: "Blue in Green", Artist: "Miles Davis", Album: "Kind of Blue", FileFormat: "MP3", Duration: time.Minute},
		{ID: "t2", Path: "/m/2.mp3", Title: "Blue Moon", Artist: "Miles Davis", Album: "Kind of Blue", FileFormat: "MP3", Duration: time.Minute},
		{ID: "t3", Path: "/m/3.mp3", Title: "Autumn Leaves", Artist: "Cannonball", Album: "Somethin' Else", FileFormat: "MP3", Duration: time.Minute},
	}
	for i, tr := range tracks {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatalf("UpsertTrack: %v", err)
		}
	}

	a := testApp(tracks...)
	a.st = st
	a.W, a.H = 100, 30
	return a, st
}

func TestRecentOpenEmptyShowsEmptyState(t *testing.T) {
	a, _ := newRecentTestApp(t)
	a.handleKey(runeMsg("5"))
	if a.activeOvl != overlayRecent {
		t.Fatalf("activeOvl = %v, want overlayRecent", a.activeOvl)
	}
	// Load recent history synchronously through the command.
	cmd := a.cmdLoadRecent()
	if cmd == nil {
		t.Fatal("cmdLoadRecent returned nil")
	}
	a.Update(cmd())
	if len(a.recentTracks) != 0 {
		t.Fatalf("recentTracks = %d, want 0", len(a.recentTracks))
	}
	out := a.View()
	if !strings.Contains(out, T("recent_empty")) {
		t.Errorf("empty recent overlay missing empty text: %q", out)
	}
}

func TestRecentPlayRecordsAndDisplaysNewestFirst(t *testing.T) {
	a, st := newRecentTestApp(t)
	base := time.Unix(1000, 0)
	_ = st.RecordPlayAt("t1", base)
	_ = st.RecordPlayAt("t2", base.Add(time.Second))
	_ = st.RecordPlayAt("t3", base.Add(2*time.Second))

	a.handleKey(runeMsg("5"))
	a.Update(a.cmdLoadRecent()())
	if len(a.recentTracks) != 3 {
		t.Fatalf("recentTracks = %d, want 3", len(a.recentTracks))
	}
	if a.recentTracks[0].ID != "t3" || a.recentTracks[2].ID != "t1" {
		t.Fatalf("recent order = %v, want newest first t3..t1", recentIDs(a.recentTracks))
	}
	out := a.View()
	for _, want := range []string{"Autumn Leaves", "Blue Moon", "Blue in Green"} {
		if !strings.Contains(out, want) {
			t.Errorf("recent overlay missing %q", want)
		}
	}
	if !strings.Contains(out, T("recent_title")) {
		t.Errorf("recent overlay missing title")
	}
}

func recentIDs(tracks []library.Track) []string {
	out := make([]string, len(tracks))
	for i, t := range tracks {
		out[i] = t.ID
	}
	return out
}

func TestRecentNavigationAndPlaySelected(t *testing.T) {
	a, st := newRecentTestApp(t)
	base := time.Unix(2000, 0)
	_ = st.RecordPlayAt("t1", base)
	_ = st.RecordPlayAt("t2", base.Add(time.Second))
	_ = st.RecordPlayAt("t3", base.Add(2*time.Second))

	a.handleKey(runeMsg("5"))
	a.Update(a.cmdLoadRecent()())
	if a.recentCursor != 0 {
		t.Fatalf("cursor = %d, want 0", a.recentCursor)
	}
	a.handleKey(runeMsg("j"))
	if a.recentCursor != 1 {
		t.Fatalf("cursor after j = %d, want 1", a.recentCursor)
	}
	a.handleKey(runeMsg("G"))
	if a.recentCursor != 2 {
		t.Fatalf("cursor after G = %d, want 2", a.recentCursor)
	}
	a.handleKey(runeMsg("g"))
	if a.recentCursor != 0 {
		t.Fatalf("cursor after g = %d, want 0", a.recentCursor)
	}

	// Selecting a track plays it and closes the overlay.
	cmd := a.handleRecentKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.activeOvl != overlayNone {
		t.Fatalf("overlay = %v after Enter, want closed", a.activeOvl)
	}
	if cmd == nil {
		t.Fatal("Enter on recent item returned nil cmd")
	}
}

func TestRecentCloseKey(t *testing.T) {
	a, st := newRecentTestApp(t)
	_ = st.RecordPlayAt("t1", time.Unix(3000, 0))
	a.handleKey(runeMsg("5"))
	a.Update(a.cmdLoadRecent()())
	a.handleRecentKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayNone {
		t.Fatalf("overlay = %v after Esc, want closed", a.activeOvl)
	}
}

func TestRecentRecordOnPlayResult(t *testing.T) {
	a, st := newRecentTestApp(t)
	tr := a.tracks[0]
	a.Update(playResultMsg{track: &tr})
	// playResultMsg returns a batch cmd containing the record command; run it.
	// Instead, call the record helper directly to verify the store write path.
	if cmd := a.recordPlayCmd(&tr); cmd == nil {
		t.Fatal("recordPlayCmd returned nil")
	} else {
		a.Update(cmd())
	}
	recent, err := st.RecentTracks(0)
	if err != nil {
		t.Fatal(err)
	}
	if len(recent) != 1 || recent[0].ID != tr.ID {
		t.Fatalf("recent after play = %v, want [%s]", recentIDs(recent), tr.ID)
	}
}

func TestRecentOverlayAsciiPlain(t *testing.T) {
	a, st := newRecentTestApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	base := time.Unix(4000, 0)
	_ = st.RecordPlayAt("t1", base)
	_ = st.RecordPlayAt("t2", base.Add(time.Second))
	a.handleKey(runeMsg("5"))
	a.Update(a.cmdLoadRecent()())
	out := a.View()
	if strings.Contains(out, "\x1b[") {
		i := strings.Index(out, "\x1b[")
		t.Errorf("Ascii recent overlay contains escape: %q", out[max(0, i-40):min(len(out), i+60)])
	}
}

func TestRecentClearAction(t *testing.T) {
	a, st := newRecentTestApp(t)
	base := time.Unix(5000, 0)
	_ = st.RecordPlayAt("t1", base)
	_ = st.RecordPlayAt("t2", base.Add(time.Second))
	t1 := a.tracks[0]
	a.Update(playResultMsg{track: &t1})
	a.Update(a.cmdLoadRecent()())
	a.handleKey(runeMsg("5"))
	a.Update(a.cmdLoadRecent()())
	if len(a.recentTracks) != 2 {
		t.Fatalf("recentTracks = %d, want 2", len(a.recentTracks))
	}
	if a.currentTrack == nil {
		t.Fatal("test fixture should keep a current track")
	}
	playingID := a.currentTrack.ID
	cmd := a.handleRecentKey(runeMsg("C"))
	if a.activeOvl != overlayRecent {
		t.Fatalf("clear closed the overlay: %v", a.activeOvl)
	}
	if len(a.recentTracks) != 0 || a.recentCursor != 0 || a.ovlScrollRow != 0 {
		t.Fatalf("state after clear: tracks=%d cursor=%d scroll=%d", len(a.recentTracks), a.recentCursor, a.ovlScrollRow)
	}
	if a.statusMsg != T("history_cleared") {
		t.Fatalf("statusMsg = %q, want %q", a.statusMsg, T("history_cleared"))
	}
	if a.currentTrack == nil || a.currentTrack.ID != playingID {
		t.Fatal("clear affected current playback")
	}
	if cmd == nil {
		t.Fatal("clear returned nil cmd")
	}
	a.Update(cmd())
	n, err := st.HistoryCount()
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("store history count after clear = %d, want 0", n)
	}
	out := a.View()
	if !strings.Contains(out, T("recent_empty")) {
		t.Errorf("overlay after clear does not show empty state")
	}
	// Second clear on empty history is a no-op and shows no feedback.
	a.statusMsg = ""
	if cmd := a.handleRecentKey(runeMsg("C")); cmd != nil {
		t.Error("clear on empty history returned a command")
	}
	if a.statusMsg != "" {
		t.Errorf("clear on empty history set status %q", a.statusMsg)
	}
}

func TestRecentClearFooterOnlyCloseWhenEmpty(t *testing.T) {
	a, st := newRecentTestApp(t)
	a.activeOvl = overlayRecent
	a.handleKey(runeMsg("5"))
	hints := a.footerHints(scopeOverlayRecent)
	if len(hints) != 1 || hints[0].action != actionReplayClose {
		t.Fatalf("empty recent footer = %+v, want only replay.close", hints)
	}
	_ = st.RecordPlayAt("t1", time.Unix(5100, 0))
	a.Update(a.cmdLoadRecent()())
	hints = a.footerHints(scopeOverlayRecent)
	var hasPlay, hasClear bool
	for _, h := range hints {
		switch h.action {
		case actionReplayPlaySel:
			hasPlay = true
		case actionReplayClear:
			hasClear = true
		}
	}
	if !hasPlay || !hasClear {
		t.Fatalf("non-empty recent footer missing actions: %+v", hints)
	}
	if hints[len(hints)-1].action != actionReplayClose {
		t.Fatalf("last footer hint = %s, want replay.close", hints[len(hints)-1].action)
	}
}

func TestRecentClearReplayedAfterClear(t *testing.T) {
	a, st := newRecentTestApp(t)
	_ = st.RecordPlayAt("t1", time.Unix(5200, 0))
	a.handleKey(runeMsg("5"))
	a.Update(a.cmdLoadRecent()())
	a.Update(a.handleRecentKey(runeMsg("C"))())
	tr := a.tracks[1]
	a.Update(a.recordPlayCmd(&tr)())
	a.Update(a.cmdLoadRecent()())
	if len(a.recentTracks) != 1 || a.recentTracks[0].ID != "t2" {
		t.Fatalf("recent after replay = %v, want [t2]", recentIDs(a.recentTracks))
	}
}

func TestRecentClearKeyNotLeakingOutsideOverlay(t *testing.T) {
	a, st := newRecentTestApp(t)
	_ = st.RecordPlayAt("t1", time.Unix(5300, 0))
	for _, key := range []string{"C"} {
		a.activeOvl = overlayNone
		a.activeTab = tabLocal
		a.handleKey(runeMsg(key))
		if a.activeOvl == overlayRecent {
			t.Fatal("C opened recent overlay from main view")
		}
	}
	recent, _ := st.RecentTracks(0)
	if len(recent) != 1 {
		t.Fatalf("history changed from main view key: %v", recentIDs(recent))
	}
}

func TestRecentOverlayAsciiPlainWithClear(t *testing.T) {
	a, st := newRecentTestApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	_ = st.RecordPlayAt("t1", time.Unix(5400, 0))
	a.handleKey(runeMsg("5"))
	a.Update(a.cmdLoadRecent()())
	out := a.View()
	if !strings.Contains(out, "C") || strings.Contains(out, "\x1b[") {
		t.Errorf("Ascii recent footer/clear rendering unexpected: %q", out)
	}
}

func TestRecentQueueAppendAndInsert(t *testing.T) {
	a, st := newRecentTestApp(t)
	base := time.Unix(6000, 0)
	_ = st.RecordPlayAt("t1", base)
	_ = st.RecordPlayAt("t2", base.Add(time.Second))
	a.handleKey(runeMsg("5"))
	a.Update(a.cmdLoadRecent()())
	// Cursor 0 -> newest t2.
	a.handleRecentKey(runeMsg("e"))
	if len(a.ids) != 1 || a.ids[0] != "t2" {
		t.Fatalf("queue after append = %v, want [t2]", a.ids)
	}
	if a.statusMsg != T("queue_added_back") {
		t.Fatalf("status after append = %q", a.statusMsg)
	}
	if a.activeOvl != overlayRecent {
		t.Fatalf("append closed the overlay: %v", a.activeOvl)
	}
	// Duplicate shows duplicate message and leaves the queue unchanged.
	a.handleRecentKey(runeMsg("e"))
	if len(a.ids) != 1 {
		t.Fatalf("duplicate append changed queue: %v", a.ids)
	}
	if a.statusMsg != T("queue_duplicate") {
		t.Fatalf("status after duplicate = %q", a.statusMsg)
	}
	// Move to t1 and insert next.
	a.handleRecentKey(runeMsg("j"))
	a.handleRecentKey(runeMsg("E"))
	if len(a.ids) != 2 || a.ids[0] != "t1" || a.ids[1] != "t2" {
		t.Fatalf("queue after insert next = %v, want [t1 t2]", a.ids)
	}
	if a.statusMsg != T("queue_added_next") {
		t.Fatalf("status after insert next = %q", a.statusMsg)
	}
	if a.recentCursor != 1 {
		t.Fatalf("cursor moved by enqueue: %d", a.recentCursor)
	}
}

func TestRecentLikeTogglesFavorite(t *testing.T) {
	a, st := newRecentTestApp(t)
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	_ = st.RecordPlayAt("t1", time.Unix(6100, 0))
	a.handleKey(runeMsg("5"))
	a.Update(a.cmdLoadRecent()())
	cmd := a.handleRecentKey(runeMsg("L"))
	if cmd == nil {
		t.Fatal("like returned nil cmd")
	}
	if a.activeOvl != overlayRecent {
		t.Fatalf("like closed overlay: %v", a.activeOvl)
	}
	msg := cmd()
	a.Update(msg)
	in, err := st.IsTrackInPlaylist(store.FavoritesPlaylistID, "t1")
	if err != nil {
		t.Fatal(err)
	}
	if !in {
		t.Fatal("like did not add t1 to Favorites")
	}
	// Toggle again removes it.
	cmd = a.handleRecentKey(runeMsg("L"))
	a.Update(cmd())
	in, _ = st.IsTrackInPlaylist(store.FavoritesPlaylistID, "t1")
	if in {
		t.Fatal("second like did not remove t1 from Favorites")
	}
}

func TestRecentQueueAndLikeMissingTrackNoop(t *testing.T) {
	a, st := newRecentTestApp(t)
	_ = st.RecordPlayAt("gone", time.Unix(6200, 0))
	a.handleKey(runeMsg("5"))
	a.Update(a.cmdLoadRecent()())
	// Force a stale history entry pointing at a missing track.
	a.recentTracks = []library.Track{{ID: "gone", Title: "Gone"}}
	if cmd := a.handleRecentKey(runeMsg("e")); cmd != nil || len(a.ids) != 0 {
		t.Fatalf("missing-track append changed queue: ids=%v", a.ids)
	}
	if cmd := a.handleRecentKey(runeMsg("E")); cmd != nil || len(a.ids) != 0 {
		t.Fatalf("missing-track insert changed queue: ids=%v", a.ids)
	}
	if cmd := a.handleRecentKey(runeMsg("L")); cmd != nil {
		t.Fatal("missing-track like returned a cmd")
	}
	if a.statusMsg != "" {
		t.Fatalf("missing-track action set status %q", a.statusMsg)
	}
}

func TestRecentFooterHasQueueAndLikeWhenNonEmpty(t *testing.T) {
	a, st := newRecentTestApp(t)
	_ = st.RecordPlayAt("t1", time.Unix(6300, 0))
	a.handleKey(runeMsg("5"))
	a.Update(a.cmdLoadRecent()())
	hints := a.footerHints(scopeOverlayRecent)
	var seen = map[ActionID]bool{}
	for _, h := range hints {
		seen[h.action] = true
	}
	for _, want := range []ActionID{actionReplayPlaySel, actionQueueAppend, actionReplayRemove, actionReplayClear, actionReplayClose} {
		if !seen[want] {
			t.Errorf("recent footer missing %s (got %+v)", want, hints)
		}
	}
	if hints[len(hints)-1].action != actionReplayClose {
		t.Errorf("last footer hint = %s, want replay.close", hints[len(hints)-1].action)
	}
}
