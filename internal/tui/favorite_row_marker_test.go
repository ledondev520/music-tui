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

func favoriteMarkerApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	restoreLangIcons(t)
	SetLang(LangEN)
	st := openActionTestStore(t)
	tracks := []library.Track{
		{ID: "t1", Path: "/m/1.mp3", Title: "Alpha Song", Artist: "A", Duration: 2 * time.Minute},
		{ID: "t2", Path: "/m/2.mp3", Title: "Beta Song", Artist: "B", Duration: 3 * time.Minute},
		{ID: "t3", Path: "/m/3.mp3", Title: "Gamma Song", Artist: "C", Duration: 4 * time.Minute},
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
	a.W, a.H = 100, 20
	a.activeTab = tabLocal
	a.view = libraryViewTracks
	a.syncRowMarquee()
	return a, st
}

func lineOf(out, needle string) string {
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, needle) {
			return line
		}
	}
	return ""
}

func TestFavoriteMarkerHiddenUntilLoaded(t *testing.T) {
	oldProf := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProf) })
	lipgloss.SetColorProfile(termenv.Ascii)
	a, st := favoriteMarkerApp(t)
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "t1", 0); err != nil {
		t.Fatal(err)
	}
	before := auditANSI.ReplaceAllString(a.View(), "")
	if strings.Contains(before, iconHeartFilled()) {
		t.Fatalf("unloaded favorite set rendered a heart:\n%s", before)
	}
	// Loading the set turns the column on.
	msg := a.cmdLoadFavoritesSet()()
	if _, ok := msg.(favoritesSetLoadedMsg); !ok {
		t.Fatalf("cmdLoadFavoritesSet returned %T", msg)
	}
	a.Update(msg)
	if !a.favoriteSetReady {
		t.Fatal("favorite set not marked ready")
	}
	out := auditANSI.ReplaceAllString(a.View(), "")
	row := lineOf(out, "Alpha Song")
	if !strings.Contains(row, iconHeartFilled()+" ") {
		t.Fatalf("favorited row missing heart marker: %q\n%s", row, out)
	}
	// Non-favorited row has no heart, keeps alignment.
	row2 := lineOf(out, "Beta Song")
	if strings.Contains(row2, iconHeartFilled()) {
		t.Fatalf("non-favorited row has heart: %q", row2)
	}
	if strWidth(row) != strWidth(row2) {
		t.Fatalf("row widths differ: %d vs %d", strWidth(row), strWidth(row2))
	}
}

func TestFavoriteMarkerUpdatesOnLikeToggle(t *testing.T) {
	oldProf := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProf) })
	lipgloss.SetColorProfile(termenv.Ascii)
	a, st := favoriteMarkerApp(t)
	a.Update(a.cmdLoadFavoritesSet()())
	a.cursorPos = 1 // t2
	if mark, _ := a.favoriteMark("t2"); mark != "  " {
		t.Fatalf("t2 unexpectedly marked before toggle: %q", mark)
	}
	cmd := a.handleKey(runeMsg("L"))
	if cmd == nil {
		t.Fatal("L returned nil")
	}
	msg := cmd()
	if fc, ok := msg.(favoriteChangedMsg); ok && fc.isFavorite {
		a.Update(fc)
	}
	if _, ok := a.favoriteSet["t2"]; !ok {
		t.Fatalf("favoriteSet not updated after like: %v", a.favoriteSet)
	}
	if mark, _ := a.favoriteMark("t2"); mark != iconHeartFilled()+" " {
		t.Fatalf("t2 marker = %q, want heart", mark)
	}
	// Toggle off again.
	cmd = a.handleKey(runeMsg("L"))
	if fc, ok := cmd().(favoriteChangedMsg); ok && !fc.isFavorite {
		a.Update(fc)
	}
	if mark, _ := a.favoriteMark("t2"); mark != "  " {
		t.Fatalf("t2 marker after unlike = %q, want blank", mark)
	}
	// Store reflects both toggles.
	in, err := st.IsTrackInPlaylist(store.FavoritesPlaylistID, "t2")
	if err != nil || in {
		t.Fatalf("t2 still favorite in store: in=%v err=%v", in, err)
	}
	_, _ = st, in
}

func TestFavoriteMarkerOnPlaylistTracksAndNarrowWidth(t *testing.T) {
	oldProf := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProf) })
	lipgloss.SetColorProfile(termenv.Ascii)
	a, st := favoriteMarkerApp(t)
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "t1", 0); err != nil {
		t.Fatal(err)
	}
	a.Update(a.cmdLoadFavoritesSet()())
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	a.playlists = []store.Playlist{{ID: "p", Name: "Mix"}}
	a.plTracks = []library.Track{a.tracks[0], a.tracks[1]}
	a.trackCursor = 1 // non-selected row uses static text
	out := auditANSI.ReplaceAllString(a.View(), "")
	row := lineOf(out, "Alpha Song")
	if !strings.Contains(row, iconHeartFilled()+" ") {
		t.Fatalf("playlist row missing heart marker: %q\n%s", row, out)
	}
	// Narrow terminal: no overflow in any profile.
	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.ANSI256, termenv.ANSI, termenv.Ascii} {
		lipgloss.SetColorProfile(prof)
		a.W, a.H = 30, 12
		for _, line := range strings.Split(auditANSI.ReplaceAllString(a.View(), ""), "\n") {
			if w := strWidth(line); w > a.W {
				t.Fatalf("profile %s line width %d > %d: %q", prof.Name(), w, a.W, line)
			}
		}
	}
}
