package tui

import (
	"database/sql"
	"strings"
	"testing"

	_ "github.com/mattn/go-sqlite3"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// playlistMissingRowsApp builds a playlist "Road" with live tracks a, c and a
// dangling playlist_tracks row for a deleted track ID.
func playlistMissingRowsApp(t *testing.T) (*App, *store.Store, store.Playlist) {
	t.Helper()
	st := openActionTestStore(t)
	tracks := []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "Alpha"},
		{ID: "c", Path: "/m/c.mp3", Title: "Gamma"},
		{ID: "ghost", Path: "/m/g.mp3", Title: "Ghost"},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "ghost", "c"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	// Simulate a deleted track whose playlist row lingers.
	db, err := sql.Open("sqlite3", st.Path())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM tracks WHERE id = 'ghost'`); err != nil {
		_ = db.Close()
		t.Fatal(err)
	}
	_ = db.Close()
	pls, err := st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	a := testApp(tracks...)
	a.st = st
	a.W, a.H = 120, 30
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.playlists = pls
	for i := range a.playlists {
		if a.playlists[i].ID == pl.ID {
			a.listCursor = i
		}
	}
	a.mqPlRow = NewMarquee("", marqueeSep)
	a.refreshPlListMaxColW()
	a.syncPlaylistRowMarquee()
	return a, st, pl
}

func TestPlaylistListShowsMissingSuffix(t *testing.T) {
	SetLang(LangEN)
	defer SetLang(LangEN)
	a, _, _ := playlistMissingRowsApp(t)
	if a.playlists[1].MissingCount != 1 {
		t.Fatalf("MissingCount = %d, want 1", a.playlists[1].MissingCount)
	}
	if got := playlistListMissingSuffix(a.playlists[1]); got != " · 1 missing" {
		t.Fatalf("suffix = %q", got)
	}
	if got := playlistListMissingSuffix(a.playlists[0]); got != "" {
		t.Fatalf("Favorites suffix = %q, want empty", got)
	}
	out := auditANSI.ReplaceAllString(a.renderPlaylistListLevel(100, 10), "")
	if !strings.Contains(out, " · 1 missing") {
		t.Fatalf("rendered playlist list missing suffix:\n%s", out)
	}
	SetLang(LangZH)
	if got := playlistListMissingSuffix(a.playlists[1]); got != " · 1 缺失" {
		t.Fatalf("zh suffix = %q", got)
	}
}

func TestPlaylistListXRemovesMissingRows(t *testing.T) {
	SetLang(LangEN)
	defer SetLang(LangEN)
	a, st, pl := playlistMissingRowsApp(t)
	if got, ok := registry.Resolve([]Scope{scopePlaylistList, scopeGlobal}, runeMsg("X"), a); !ok || got != actionPlaylistRemoveMissing {
		t.Fatalf("X in playlist list resolved to %q ok=%v, want %s", got, ok, actionPlaylistRemoveMissing)
	}
	cmd := a.handlePlaylistListKey(runeMsg("X"))
	if cmd == nil {
		t.Fatal("X returned nil command")
	}
	msg, ok := cmd().(playlistsLoadedMsg)
	if !ok {
		t.Fatalf("X msg = %T, want playlistsLoadedMsg", cmd())
	}
	if msg.err != nil || msg.successMsg != "Removed 1 missing tracks from Road" {
		t.Fatalf("msg = %+v", msg)
	}
	if _, c2 := a.Update(msg); c2 != nil {
		// playlistsLoadedMsg may schedule restore work; not required to be nil
		_ = c2
	}
	if n, _ := st.MissingTrackCount(pl.ID); n != 0 {
		t.Fatalf("missing count after X = %d, want 0", n)
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil || len(tracks) != 2 || tracks[0].ID != "a" || tracks[1].ID != "c" {
		t.Fatalf("tracks after X = %+v err=%v", tracks, err)
	}
	// Second press: nothing missing -> localized no-op status.
	msg2, ok := a.handlePlaylistListKey(runeMsg("X"))().(playlistsLoadedMsg)
	if !ok || msg2.successMsg != "No missing tracks" {
		t.Fatalf("second X msg = %+v", msg2)
	}
}
