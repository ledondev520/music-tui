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

func newDuplicateLikeApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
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
	a := testApp(tracks...)
	a.st = st
	a.W, a.H = 100, 30
	a.Update(a.cmdLoadFavoritesSet()())
	a.handleKey(runeMsg("7"))
	return a, st
}

func TestDuplicatesGroupLikeTogglesWholeGroup(t *testing.T) {
	a, st := newDuplicateLikeApp(t)
	// Group order: Green (Bill, members c,d; best d) first, then Blue (a,b).
	// No member is favorited yet: L favorites the whole group.
	cmd := a.handleKey(runeMsg("L"))
	if cmd == nil {
		t.Fatal("L on duplicates group returned nil")
	}
	msg, ok := cmd().(favoritesGroupChangedMsg)
	if !ok {
		t.Fatalf("L msg = %T, want favoritesGroupChangedMsg", cmd())
	}
	if !msg.favorite || msg.changed != 2 {
		t.Fatalf("group like msg = %+v, want favorite changed 2", msg)
	}
	a.Update(msg)
	for _, id := range []string{"c", "d"} {
		if in, _ := st.IsTrackInPlaylist(store.FavoritesPlaylistID, id); !in {
			t.Fatalf("%s not favorited after group like", id)
		}
		if _, ok := a.favoriteSet[id]; !ok {
			t.Fatalf("%s missing from favoriteSet after group like", id)
		}
	}
	if in, _ := st.IsTrackInPlaylist(store.FavoritesPlaylistID, "a"); in {
		t.Fatal("other group member a unexpectedly favorited")
	}
	if a.activeOvl != overlayDuplicates {
		t.Fatalf("group like closed overlay: %v", a.activeOvl)
	}
	out := auditANSI.ReplaceAllString(a.renderDuplicatesOverlay(), "")
	if !strings.Contains(lineOf(out, "Portrait"), iconHeartFilled()+" ") {
		t.Fatalf("favorited group row missing heart:\n%s", out)
	}
	// Second L sees a favorited member and removes every favorited member.
	cmd = a.handleKey(runeMsg("L"))
	msg, ok = cmd().(favoritesGroupChangedMsg)
	if !ok || msg.favorite || msg.changed != 2 {
		t.Fatalf("group unlike msg = %+v, want unfavorite changed 2", msg)
	}
	a.Update(msg)
	for _, id := range []string{"c", "d"} {
		if in, _ := st.IsTrackInPlaylist(store.FavoritesPlaylistID, id); in {
			t.Fatalf("%s still favorited after group unlike", id)
		}
		if _, ok := a.favoriteSet[id]; ok {
			t.Fatalf("%s still in favoriteSet after group unlike", id)
		}
	}
	out = auditANSI.ReplaceAllString(a.renderDuplicatesOverlay(), "")
	if strings.Contains(out, iconHeartFilled()) {
		t.Fatalf("heart remained after group unlike:\n%s", out)
	}
}

func TestDuplicatesGroupLikePartialAndEmptyGroup(t *testing.T) {
	a, st := newDuplicateLikeApp(t)
	// Only the non-best member c is favorited: L removes just c (any member
	// favorited means unfavorite the group).
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "c", 0); err != nil {
		t.Fatal(err)
	}
	a.favoriteSet["c"] = struct{}{}
	cmd := a.handleKey(runeMsg("L"))
	msg, ok := cmd().(favoritesGroupChangedMsg)
	if !ok || msg.favorite || msg.changed != 1 || strings.Join(msg.ids, ",") != "c" {
		t.Fatalf("partial unlike msg = %+v", msg)
	}
	a.Update(msg)
	if in, _ := st.IsTrackInPlaylist(store.FavoritesPlaylistID, "c"); in {
		t.Fatal("c still favorited after partial unlike")
	}
	// Group whose members all vanished from the library is a no-op.
	a.dupGroups = []library.DuplicateGroup{{
		Tracks:    []library.Track{{ID: "ghost", Path: "/m/ghost.mp3", Title: "Ghost"}},
		BestIndex: 0,
	}}
	a.dupCursor = 0
	if cmd := a.handleKey(runeMsg("L")); cmd != nil {
		t.Fatalf("empty group L returned %T, want nil", cmd())
	}
	// No groups at all is also a no-op.
	a.dupGroups = nil
	a.dupCursor = 0
	if cmd := a.handleKey(runeMsg("L")); cmd != nil {
		t.Fatalf("no groups L returned %T, want nil", cmd())
	}
}
