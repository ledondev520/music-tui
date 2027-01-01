package store

import (
	"path/filepath"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

func TestInsertTrackAtPosition(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "ins.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "b", "c", "d", "e"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/m/" + id + ".mp3", Title: id}, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "b", "c"} {
		if err := st.AddTrackToPlaylist(pl.ID, id, i); err != nil {
			t.Fatal(err)
		}
	}
	ids := func() string {
		tracks, err := st.GetPlaylistTracks(pl.ID)
		if err != nil {
			t.Fatal(err)
		}
		out := ""
		for i := range tracks {
			if i > 0 {
				out += ","
			}
			out += tracks[i].ID
		}
		return out
	}
	if ok, err := st.InsertTrackAtPosition(pl.ID, "d", 0); err != nil || !ok {
		t.Fatalf("insert d: %v %v", ok, err)
	}
	if ok, err := st.InsertTrackAtPosition(pl.ID, "e", 2); err != nil || !ok {
		t.Fatalf("insert e: %v %v", ok, err)
	}
	if got := ids(); got != "d,a,e,b,c" {
		t.Fatalf("order = %s, want d,a,e,b,c", got)
	}
	// Existing track is not moved.
	if ok, err := st.InsertTrackAtPosition(pl.ID, "b", 0); err != nil || ok {
		t.Fatalf("existing b: %v %v", ok, err)
	}
	if got := ids(); got != "d,a,e,b,c" {
		t.Fatalf("order after existing = %s", got)
	}
	// Out-of-range position appends.
	if err := st.RemoveTrackFromPlaylist(pl.ID, "e"); err != nil {
		t.Fatal(err)
	}
	if ok, err := st.InsertTrackAtPosition(pl.ID, "e", 99); err != nil || !ok {
		t.Fatalf("append e: %v %v", ok, err)
	}
	if got := ids(); got != "d,a,b,c,e" {
		t.Fatalf("order after append = %s, want d,a,b,c,e", got)
	}
}
