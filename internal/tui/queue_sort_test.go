package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
)

func queueSortApp() *App {
	a := testApp(
		library.Track{ID: "t1", Path: "/m/1.mp3", Title: "Zebra", Artist: "B", FileFormat: "MP3"},
		library.Track{ID: "t2", Path: "/m/2.mp3", Title: "apple", Artist: "A", FileFormat: "FLAC"},
		library.Track{ID: "t3", Path: "/m/3.mp3", Title: "Album", Artist: "C", FileFormat: "MP3"},
	)
	a.W, a.H = 100, 30
	a.activeTab = tabLocal
	a.ids = []string{"t1", "t2", "t3"}
	a.cursor = 1
	a.activeOvl = overlayQueue
	a.ovlScrollRow = 0
	return a
}

func TestQueueSortCyclesByFieldAndPersistsLocalOrder(t *testing.T) {
	a := queueSortApp()
	beforeLocal := a.sortOrder
	a.handleQueueKey(runeMsg("o"))
	if a.queueSortOrder != library.SortTitle {
		t.Fatalf("queueSortOrder = %v, want SortTitle", a.queueSortOrder)
	}
	// Title order: Album (t3), apple (t2), Zebra (t1).
	if got := strings.Join(a.ids, ","); got != "t3,t2,t1" {
		t.Fatalf("after title sort = %s", got)
	}
	if a.cursor != 0 || a.ovlScrollRow != 0 {
		t.Fatalf("cursor=%d scroll=%d, want 0,0", a.cursor, a.ovlScrollRow)
	}
	if !strings.Contains(a.statusMsg, "Title") {
		t.Fatalf("status = %q, want Title label", a.statusMsg)
	}
	if a.sortOrder != beforeLocal {
		t.Fatalf("library sort order changed: %v -> %v", beforeLocal, a.sortOrder)
	}
	if a.undoClear == nil || a.undoClear.kind != undoQueueSortOp {
		t.Fatalf("undo snapshot = %#v, want sort snapshot", a.undoClear)
	}
	// Next press: album order (Album shows no Album field -> empty album for all,
	// ties fall back to default artist/album: A (t2), B (t1), C (t3)).
	a.handleQueueKey(runeMsg("o"))
	if a.queueSortOrder != library.SortAlbum {
		t.Fatalf("queueSortOrder = %v, want SortAlbum", a.queueSortOrder)
	}
	if got := strings.Join(a.ids, ","); got != "t2,t1,t3" {
		t.Fatalf("after album sort = %s", got)
	}
}

func TestQueueSortClearsFilterAndResetsCursor(t *testing.T) {
	a := queueSortApp()
	a.searchInput.SetValue("e")
	a.applyQueueFilter()
	if a.qQuery == "" || a.qFiltered == nil {
		t.Fatal("setup filter not applied")
	}
	a.cursor = a.queueViewLen() - 1
	a.handleQueueKey(runeMsg("o"))
	if a.qQuery != "" || a.qFiltered != nil || a.searchInput.Value() != "" {
		t.Fatalf("filter not cleared: q=%q filtered=%v input=%q", a.qQuery, a.qFiltered, a.searchInput.Value())
	}
	if a.cursor != 0 || a.queueViewLen() != 3 {
		t.Fatalf("cursor=%d view=%d, want 0 and 3", a.cursor, a.queueViewLen())
	}
}

func TestQueueSortKeepsMissingEntriesInPlace(t *testing.T) {
	a := queueSortApp()
	// "ghost" is not in the library: its index must stay untouched.
	a.ids = []string{"t1", "ghost", "t3", "t2"}
	a.handleQueueKey(runeMsg("o")) // title: t3 (Album), t2 (apple), t1 (Zebra)
	if got := strings.Join(a.ids, ","); got != "t3,ghost,t2,t1" {
		t.Fatalf("sorted with missing entry = %s, want t3,ghost,t2,t1", got)
	}
}

func TestQueueSortSingleAndEmptyNoop(t *testing.T) {
	a := queueSortApp()
	a.ids = []string{"t1"}
	a.statusMsg = ""
	a.handleQueueKey(runeMsg("o"))
	if len(a.ids) != 1 || a.statusMsg != "" || a.queueSortOrder != library.SortArtistAlbum {
		t.Fatalf("single-entry sort changed state: ids=%v status=%q order=%v", a.ids, a.statusMsg, a.queueSortOrder)
	}
	a.ids = nil
	a.handleQueueKey(runeMsg("o"))
	if a.queueSortOrder != library.SortArtistAlbum {
		t.Fatalf("empty queue advanced sort order to %v", a.queueSortOrder)
	}
}

func TestQueueSortUndoRestoresOrderAndCursor(t *testing.T) {
	a := queueSortApp()
	a.cursor = 1 // t2
	a.handleQueueKey(runeMsg("o"))
	if got := strings.Join(a.ids, ","); got != "t3,t2,t1" {
		t.Fatalf("after sort = %s", got)
	}
	a.handleQueueKey(runeMsg("u"))
	if got := strings.Join(a.ids, ","); got != "t1,t2,t3" {
		t.Fatalf("after undo = %s, want t1,t2,t3", got)
	}
	if a.cursor != 1 {
		t.Fatalf("cursor after undo = %d, want 1", a.cursor)
	}
	if !strings.Contains(a.statusMsg, "3") {
		t.Fatalf("status = %q, want restored notice", a.statusMsg)
	}
	if a.undoClear != nil {
		t.Fatal("snapshot not consumed")
	}
}

func TestQueueSortUndoOnlyLatestAndExpiresOnChange(t *testing.T) {
	a := queueSortApp()
	a.handleQueueKey(runeMsg("o")) // title: t3,t2,t1
	a.handleQueueKey(runeMsg("o")) // album: t2,t1,t3
	if got := strings.Join(a.ids, ","); got != "t2,t1,t3" {
		t.Fatalf("after two sorts = %s", got)
	}
	// Undo returns to the state before the second sort.
	a.handleQueueKey(runeMsg("u"))
	if got := strings.Join(a.ids, ","); got != "t3,t2,t1" {
		t.Fatalf("after undo = %s, want t3,t2,t1", got)
	}

	b := queueSortApp()
	b.handleQueueKey(runeMsg("o"))
	b.enqueue("t4", false)
	before := append([]string(nil), b.ids...)
	b.handleQueueKey(runeMsg("u"))
	if strings.Join(b.ids, ",") != strings.Join(before, ",") || b.statusMsg != T("undo_expired") {
		t.Fatalf("expired after enqueue: ids=%v status=%q", b.ids, b.statusMsg)
	}

	c := queueSortApp()
	c.handleQueueKey(runeMsg("o"))
	c.undoClear.expiresAt = time.Now().Add(-time.Second)
	beforeC := append([]string(nil), c.ids...)
	c.handleQueueKey(runeMsg("u"))
	if strings.Join(c.ids, ",") != strings.Join(beforeC, ",") || c.statusMsg != T("undo_expired") {
		t.Fatalf("expired sort undo changed state: %v %q", c.ids, c.statusMsg)
	}
}

func TestQueueSortKeymapAndReadme(t *testing.T) {
	a := queueSortApp()
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("o"), a); !ok || got != actionQueueSort {
		t.Fatalf("o in queue overlay resolved to %q, want %s", got, actionQueueSort)
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Sort queue") {
		t.Fatal("README key table missing Sort queue")
	}
	// Other scopes keep their own o bindings.
	b := testApp()
	b.activeTab = tabLocal
	if got, ok := registry.Resolve(b.activeScopes(), runeMsg("o"), b); !ok || got != actionCycleSort {
		t.Fatalf("o in local tracks resolved to %q, want %s", got, actionCycleSort)
	}
	c := testApp()
	c.activeTab = tabPlaylist
	c.depth = playlistDepthTracks
	if got, ok := registry.Resolve(c.activeScopes(), runeMsg("o"), c); !ok || got != actionPlaylistSort {
		t.Fatalf("o in playlist tracks resolved to %q, want %s", got, actionPlaylistSort)
	}
}
