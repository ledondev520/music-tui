package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func overlayFavApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	restoreLangIcons(t)
	SetLang(LangEN)
	st := openActionTestStore(t)
	tracks := []library.Track{
		{ID: "t1", Path: "/m/1.mp3", Title: "Alpha Song", Artist: "A", Duration: 2 * time.Minute},
		{ID: "t2", Path: "/m/2.mp3", Title: "Beta Song", Artist: "B", Duration: 3 * time.Minute},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	a := testApp(tracks...)
	a.st = st
	a.W, a.H = 100, 30
	a.ids = []string{"t1", "t2"}
	return a, st
}

func TestQueueOverlayFavoriteMarker(t *testing.T) {
	oldProf := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProf) })
	lipgloss.SetColorProfile(termenv.Ascii)
	a, st := overlayFavApp(t)
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "t2", 0); err != nil {
		t.Fatal(err)
	}
	// Unloaded: no heart in the overlay.
	a.activeOvl = overlayQueue
	out := auditANSI.ReplaceAllString(a.renderQueueOverlay(), "")
	if strings.Contains(out, iconHeartFilled()) {
		t.Fatalf("unloaded queue overlay shows heart:\n%s", out)
	}
	a.Update(a.cmdLoadFavoritesSet()())
	out = auditANSI.ReplaceAllString(a.renderQueueOverlay(), "")
	row1 := lineOf(out, "Alpha Song")
	row2 := lineOf(out, "Beta Song")
	if strings.Contains(row1, iconHeartFilled()) {
		t.Fatalf("non-favorite queue row has heart: %q", row1)
	}
	if !strings.Contains(row2, iconHeartFilled()+" ") {
		t.Fatalf("favorite queue row missing heart: %q\n%s", row2, out)
	}
	if strWidth(row1) != strWidth(row2) {
		t.Fatalf("queue row widths differ: %d vs %d", strWidth(row1), strWidth(row2))
	}
}

func TestQueueOverlayLikeKeyTogglesMarker(t *testing.T) {
	oldProf := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProf) })
	lipgloss.SetColorProfile(termenv.Ascii)
	a, st := overlayFavApp(t)
	a.Update(a.cmdLoadFavoritesSet()())
	a.activeOvl = overlayQueue
	a.cursor = 0
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("L"), a); !ok || got != actionLike {
		t.Fatalf("queue overlay L = %q, want %s", got, actionLike)
	}
	cmd := a.handleQueueKey(runeMsg("L"))
	if cmd == nil {
		t.Fatal("L returned nil")
	}
	if fc, ok := cmd().(favoriteChangedMsg); ok && fc.isFavorite {
		a.Update(fc)
	}
	if mark, _ := a.favoriteMark("t1"); mark != iconHeartFilled()+" " {
		t.Fatalf("t1 marker after like = %q", mark)
	}
	if in, _ := st.IsTrackInPlaylist(store.FavoritesPlaylistID, "t1"); !in {
		t.Fatal("t1 not in Favorites after L")
	}
	out := auditANSI.ReplaceAllString(a.renderQueueOverlay(), "")
	if !strings.Contains(lineOf(out, "Alpha Song"), iconHeartFilled()+" ") {
		t.Fatalf("queue row missing heart after like:\n%s", out)
	}
	// Unlike again.
	cmd = a.handleQueueKey(runeMsg("L"))
	if fc, ok := cmd().(favoriteChangedMsg); ok && !fc.isFavorite {
		a.Update(fc)
	}
	if mark, _ := a.favoriteMark("t1"); mark != "  " {
		t.Fatalf("t1 marker after unlike = %q", mark)
	}
}

func TestRecentAndTopPlayedFavoriteMarker(t *testing.T) {
	oldProf := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProf) })
	lipgloss.SetColorProfile(termenv.Ascii)
	a, st := overlayFavApp(t)
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "t1", 0); err != nil {
		t.Fatal(err)
	}
	a.Update(a.cmdLoadFavoritesSet()())
	a.activeOvl = overlayRecent
	a.recentTracks = []library.Track{a.tracks[0], a.tracks[1]}
	a.recentTimes = []time.Time{time.Now(), time.Now().Add(-time.Hour)}
	out := auditANSI.ReplaceAllString(a.renderRecentOverlay(), "")
	row1 := lineOf(out, "Alpha Song")
	row2 := lineOf(out, "Beta Song")
	if !strings.Contains(row1, iconHeartFilled()+" ") {
		t.Fatalf("recent favorite row missing heart: %q\n%s", row1, out)
	}
	if strings.Contains(row2, iconHeartFilled()) {
		t.Fatalf("recent non-favorite row has heart: %q", row2)
	}
	if strWidth(row1) != strWidth(row2) {
		t.Fatalf("recent row widths differ: %d vs %d", strWidth(row1), strWidth(row2))
	}
	a.activeOvl = overlayTopPlayed
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	a.tpEntries = []store.PlayStatEntry{
		{Track: a.tracks[0], PlayCount: 3, LastPlayedAt: base},
		{Track: a.tracks[1], PlayCount: 1, LastPlayedAt: base},
	}
	out = auditANSI.ReplaceAllString(a.renderTopPlayedOverlay(), "")
	row1 = lineOf(out, "Alpha Song")
	row2 = lineOf(out, "Beta Song")
	if !strings.Contains(row1, iconHeartFilled()+" ") {
		t.Fatalf("top-played favorite row missing heart: %q\n%s", row1, out)
	}
	if strings.Contains(row2, iconHeartFilled()) {
		t.Fatalf("top-played non-favorite row has heart: %q", row2)
	}
	if strWidth(row1) != strWidth(row2) {
		t.Fatalf("top-played row widths differ: %d vs %d", strWidth(row1), strWidth(row2))
	}
}

func TestQueueOverlayFavoriteMarkerFooterUnchangedAndNarrow(t *testing.T) {
	a, st := overlayFavApp(t)
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "t1", 0); err != nil {
		t.Fatal(err)
	}
	a.Update(a.cmdLoadFavoritesSet()())
	a.activeOvl = overlayQueue
	want := []ActionID{actionQueuePlaySel, actionQueueMoveDown, actionQueueRemove, actionQueueClose}
	for i, id := range want {
		if footerSlots[scopeOverlayQueue][i] != id {
			t.Fatalf("queue footer slot %d = %s, want %s", i, footerSlots[scopeOverlayQueue][i], id)
		}
	}
	oldProf := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProf) })
	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.ANSI256, termenv.ANSI, termenv.Ascii} {
		lipgloss.SetColorProfile(prof)
		a.W, a.H = 40, 16
		for _, line := range strings.Split(auditANSI.ReplaceAllString(a.View(), ""), "\n") {
			if w := strWidth(line); w > a.W {
				t.Fatalf("profile %s line width %d > %d: %q", prof.Name(), w, a.W, line)
			}
		}
	}
}

func TestDuplicatesOverlayFavoriteMarker(t *testing.T) {
	oldProf := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProf) })
	lipgloss.SetColorProfile(termenv.Ascii)
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() { SetLang(oldLang); setIconSet(oldIcons) })
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)

	st := openActionTestStore(t)
	tracks := []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "Blue", Artist: "Miles", Album: "Kind", FileFormat: "MP3", Duration: time.Minute},
		{ID: "b", Path: "/m/b.flac", Title: "Blue", Artist: "Miles", Album: "Kind", FileFormat: "FLAC", Duration: time.Minute},
		{ID: "c", Path: "/m/c.mp3", Title: "Green", Artist: "Bill", Album: "Portrait", FileFormat: "MP3", Duration: time.Minute},
		{ID: "d", Path: "/m/d.wav", Title: "Green", Artist: "Bill", Album: "Portrait", FileFormat: "WAV", Duration: time.Minute},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "d", 0); err != nil {
		t.Fatal(err)
	}
	a := testApp(tracks...)
	a.st = st
	a.W, a.H = 100, 30
	a.handleKey(runeMsg("7"))
	// Unloaded favorites set: no heart.
	if out := auditANSI.ReplaceAllString(a.renderDuplicatesOverlay(), ""); strings.Contains(out, iconHeartFilled()) {
		t.Fatalf("unloaded duplicates overlay shows heart:\n%s", out)
	}
	a.Update(a.cmdLoadFavoritesSet()())
	out := auditANSI.ReplaceAllString(a.renderDuplicatesOverlay(), "")
	// Group order: Green (best d, favorited) first, then Blue (best b).
	greenRow := lineOf(out, "Portrait")
	blueRow := lineOf(out, "Kind")
	if !strings.Contains(greenRow, iconHeartFilled()+" ") {
		t.Fatalf("favorited group missing heart: %q", greenRow)
	}
	if strings.Contains(blueRow, iconHeartFilled()) {
		t.Fatalf("non-favorited group has heart: %q", blueRow)
	}
}
