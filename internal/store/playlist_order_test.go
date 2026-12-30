package store

import (
	"path/filepath"
	"strings"
	"testing"
)

func openPlaylistOrderStore(t *testing.T) *Store {
	t.Helper()
	st, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestPlaylistOrderAndReorderPlaylists(t *testing.T) {
	st := openPlaylistOrderStore(t)
	ids := map[string]string{} // name -> id
	for _, name := range []string{"Alpha", "Bravo", "Charlie"} {
		pl, err := st.CreatePlaylist(name)
		if err != nil {
			t.Fatal(err)
		}
		ids[name] = pl.ID
	}
	order, err := st.PlaylistOrder()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{ids["Alpha"], ids["Bravo"], ids["Charlie"]}
	if strings.Join(order, ",") != strings.Join(want, ",") {
		t.Fatalf("order = %v, want %v", order, want)
	}
	newOrder := []string{ids["Charlie"], ids["Alpha"], ids["Bravo"]}
	if err := st.ReorderPlaylists(newOrder); err != nil {
		t.Fatalf("reorder: %v", err)
	}
	order, err = st.PlaylistOrder()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(order, ",") != strings.Join(newOrder, ",") {
		t.Fatalf("after reorder = %v, want %v", order, newOrder)
	}
	// GetPlaylists follows the new order.
	pls, err := st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	if len(pls) != 3 {
		t.Fatalf("playlists = %+v", pls)
	}
	if pls[0].ID != ids["Charlie"] || pls[1].ID != ids["Alpha"] || pls[2].ID != ids["Bravo"] {
		t.Fatalf("display order = %s,%s,%s", pls[0].Name, pls[1].Name, pls[2].Name)
	}
	// Favorites can never be passed as a movable playlist.
	if err := st.ReorderPlaylists([]string{FavoritesPlaylistID, ids["Alpha"], ids["Bravo"], ids["Charlie"]}); err == nil {
		t.Fatal("reorder accepted Favorites")
	}
}

func TestReorderPlaylistsValidationAndNoops(t *testing.T) {
	st := openPlaylistOrderStore(t)
	// Empty store: empty reorder is a no-op, non-empty is an error.
	if err := st.ReorderPlaylists(nil); err != nil {
		t.Fatalf("empty reorder: %v", err)
	}
	if err := st.ReorderPlaylists([]string{"x"}); err == nil {
		t.Fatal("reorder on empty store accepted unknown id")
	}
	plA, _ := st.CreatePlaylist("Alpha")
	plB, _ := st.CreatePlaylist("Bravo")
	if err := st.ReorderPlaylists([]string{plA.ID}); err == nil {
		t.Fatal("missing playlist accepted")
	}
	if err := st.ReorderPlaylists([]string{plA.ID, plA.ID}); err == nil {
		t.Fatal("duplicate playlist accepted")
	}
	if err := st.ReorderPlaylists([]string{plA.ID, "nope"}); err == nil {
		t.Fatal("unknown playlist accepted")
	}
	if err := st.ReorderPlaylists([]string{plA.ID, plB.ID}); err != nil {
		t.Fatalf("valid reorder: %v", err)
	}
	order, _ := st.PlaylistOrder()
	if len(order) != 2 || order[0] != plA.ID || order[1] != plB.ID {
		t.Fatalf("order = %v", order)
	}
}
