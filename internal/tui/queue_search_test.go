package tui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func newQueueSearchApp(t *testing.T) *App {
	t.Helper()
	tracks := []library.Track{
		{ID: "t1", Path: "/m/1.mp3", Title: "Blue in Green", Artist: "Miles Davis", Album: "Kind of Blue", FileFormat: "MP3"},
		{ID: "t2", Path: "/m/2.mp3", Title: "Blue Moon", Artist: "Miles Davis", Album: "Kind of Blue", FileFormat: "MP3"},
		{ID: "t3", Path: "/m/3.mp3", Title: "Autumn Leaves", Artist: "Cannonball", Album: "Somethin' Else", FileFormat: "MP3"},
	}
	a := testApp(tracks...)
	a.W, a.H = 100, 30
	a.activeTab = tabLocal
	a.searchInput = textinput.New()
	a.ids = []string{"t1", "t2", "t3"}
	a.activeOvl = overlayQueue
	a.cursor = 0
	a.ovlScrollRow = 0
	return a
}

func (a *App) openQueueSearch(t *testing.T) {
	t.Helper()
	if cmd := a.handleQueueKey(runeMsg("/")); cmd == nil {
		if a.activeOvl != overlayQueueSearch {
			t.Fatal("slash did not open queue search")
		}
	}
	if a.activeOvl != overlayQueueSearch {
		t.Fatalf("activeOvl = %v, want overlayQueueSearch", a.activeOvl)
	}
}

func (a *App) typeQueueQuery(q string) {
	a.searchInput.SetValue(q)
	a.applyQueueFilter()
}

func TestQueueSearchFiltersDisplayedRows(t *testing.T) {
	a := newQueueSearchApp(t)
	a.openQueueSearch(t)
	for _, r := range "blue" {
		a.handleSearchKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if a.searchInput.Value() != "blue" {
		t.Fatalf("input = %q, want blue", a.searchInput.Value())
	}
	if a.queueViewLen() != 2 {
		t.Fatalf("filtered rows = %d, want 2", a.queueViewLen())
	}
	if got := a.queueIDAt(0); got != "t1" {
		t.Fatalf("row 0 = %q, want t1", got)
	}
	if len(a.ids) != 3 || a.ids[0] != "t1" || a.ids[2] != "t3" {
		t.Fatalf("queue modified by filter: %v", a.ids)
	}
}

func TestQueueSearchNavigationAndMove(t *testing.T) {
	a := newQueueSearchApp(t)
	a.openQueueSearch(t)
	a.typeQueueQuery("blue")
	a.handleSearchKey(tea.KeyMsg{Type: tea.KeyDown})
	if a.cursor != 1 {
		t.Fatalf("cursor = %d, want 1", a.cursor)
	}
	if got := a.queueIDAt(a.cursor); got != "t2" {
		t.Fatalf("cursor row = %q, want t2", got)
	}
	// Move the selected filtered row down: swaps t2 with t3 in the real queue.
	a.handleQueueKey(runeMsg("J"))
	if len(a.ids) != 3 || a.ids[0] != "t1" || a.ids[1] != "t3" || a.ids[2] != "t2" {
		t.Fatalf("queue after move = %v, want [t1 t3 t2]", a.ids)
	}
	if a.queueViewLen() != 2 || a.queueIDAt(a.cursor) != "t2" {
		t.Fatalf("selection after move = row %d id %q len %d, want t2 len 2", a.cursor, a.queueIDAt(a.cursor), a.queueViewLen())
	}
}

func TestQueueSearchRemoveAndPlaySelected(t *testing.T) {
	a := newQueueSearchApp(t)
	a.openQueueSearch(t)
	a.typeQueueQuery("autumn")
	if a.queueViewLen() != 1 || a.queueIDAt(0) != "t3" {
		t.Fatalf("view = len %d id %q, want t3", a.queueViewLen(), a.queueIDAt(0))
	}
	cmd := a.handleSearchKey(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("Enter on filtered queue row returned nil cmd")
	}
	if a.activeOvl != overlayNone {
		t.Fatalf("overlay = %v after Enter, want closed", a.activeOvl)
	}
	// play_selected removes entries before the played one (t1, t2 here) and
	// consumes the played entry itself, leaving the rest.
	if len(a.ids) != 0 {
		t.Fatalf("queue after play_selected = %v, want empty", a.ids)
	}
}

func TestQueueSearchRemoveFiltered(t *testing.T) {
	a := newQueueSearchApp(t)
	a.openQueueSearch(t)
	a.typeQueueQuery("blue")
	a.handleSearchKey(tea.KeyMsg{Type: tea.KeyEnter}) // plays t1, closes overlay, removes t1
	_ = a
	a2 := newQueueSearchApp(t)
	a2.openQueueSearch(t)
	a2.typeQueueQuery("miles")
	a2.activeOvl = overlayQueue // close search keeping filter
	a2.searchInput.Blur()
	a2.handleQueueKey(runeMsg("x"))
	if len(a2.ids) != 2 || a2.ids[0] != "t2" || a2.ids[1] != "t3" {
		t.Fatalf("queue after filtered remove = %v, want [t2 t3]", a2.ids)
	}
}

func TestQueueSearchEscCascadesAndChip(t *testing.T) {
	a := newQueueSearchApp(t)
	a.openQueueSearch(t)
	a.typeQueueQuery("blue")
	// First Esc: cancel input and clear filter, stay in queue overlay.
	a.handleSearchKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayQueue {
		t.Fatalf("overlay after first Esc = %v, want queue", a.activeOvl)
	}
	if a.qQuery != "" || a.queueViewLen() != 3 {
		t.Fatalf("filter not cleared: q=%q len=%d", a.qQuery, a.queueViewLen())
	}
	// Filter visible after closing input: esc resolves clear_filter, then queue.close.
	a.typeQueueQuery("blue")
	a.activeOvl = overlayQueue
	a.searchInput.Blur()
	action, ok := registry.Resolve([]Scope{scopeOverlayQueue, scopeGlobal}, tea.KeyMsg{Type: tea.KeyEsc}, a)
	if !ok || action != actionClearFilter {
		t.Fatalf("esc with filter resolved to %q ok=%v, want clear_filter", action, ok)
	}
	out := a.View()
	if !strings.Contains(out, "blue") {
		t.Fatalf("filter chip missing query:\n%s", out)
	}
	a.handleQueueKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayQueue || a.qQuery != "" || a.queueViewLen() != 3 {
		t.Fatalf("clear_filter did not stay open and clear: ovl=%v q=%q len=%d", a.activeOvl, a.qQuery, a.queueViewLen())
	}
	action, ok = registry.Resolve([]Scope{scopeOverlayQueue, scopeGlobal}, tea.KeyMsg{Type: tea.KeyEsc}, a)
	if !ok || action != actionQueueClose {
		t.Fatalf("esc without filter resolved to %q ok=%v, want queue.close", action, ok)
	}
	a.handleQueueKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayNone {
		t.Fatalf("overlay after second Esc = %v, want closed", a.activeOvl)
	}
}

func TestQueueSearchEmptyState(t *testing.T) {
	a := newQueueSearchApp(t)
	a.openQueueSearch(t)
	a.typeQueueQuery("zzz")
	if a.queueViewLen() != 0 {
		t.Fatalf("no-match view len = %d, want 0", a.queueViewLen())
	}
	out := a.View()
	if !strings.Contains(out, "zzz") || !strings.Contains(out, T("search_clear_hint")) {
		t.Fatalf("empty state missing query or hint:\n%s", out)
	}
	if strings.Contains(out, "\x1b[") {
		t.Fatal("Ascii queue search view contains SGR")
	}
}

func TestQueueSearchClearQueueClearsFilter(t *testing.T) {
	a := newQueueSearchApp(t)
	a.openQueueSearch(t)
	a.typeQueueQuery("blue")
	a.activeOvl = overlayQueue
	a.searchInput.Blur()
	a.handleQueueKey(runeMsg("C"))
	if len(a.ids) != 0 || a.qQuery != "" || a.qFiltered != nil || a.searchInput.Value() != "" {
		t.Fatalf("after clear: ids=%v q=%q filtered=%v input=%q", a.ids, a.qQuery, a.qFiltered, a.searchInput.Value())
	}
}

func TestQueueSearchReopenKeepsFilter(t *testing.T) {
	a := newQueueSearchApp(t)
	a.openQueueSearch(t)
	a.typeQueueQuery("autumn")
	a.activeOvl = overlayQueue
	a.searchInput.Blur()
	// Close overlay with explicit queue close keeps filter? Reopen keeps query.
	a.handleKey(runeMsg("4"))
	if a.activeOvl != overlayQueue {
		t.Fatalf("overlay = %v after 4", a.activeOvl)
	}
	if a.qQuery != "autumn" || a.queueViewLen() != 1 {
		t.Fatalf("filter lost on reopen: q=%q len=%d", a.qQuery, a.queueViewLen())
	}
	if a.searchInput.Value() != "autumn" {
		t.Fatalf("input after reopen = %q, want autumn", a.searchInput.Value())
	}
}

func TestQueueSearchPersistedQueueStillFilters(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "q.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	a := newQueueSearchApp(t)
	a.st = st
	a.ids = []string{"t1", "t2"}
	a.saveSession()
	raw, _ := st.GetSetting(store.KeyQueueIDs)
	if raw != `["t1","t2"]` {
		t.Fatalf("queue_ids = %q, want full queue even while filtered", raw)
	}
}

func TestQueueSearchPrefixSemantics(t *testing.T) {
	tracks := []library.Track{
		{ID: "t1", Path: "/m/1.mp3", Title: "Blue in Green", Artist: "Miles Davis", Album: "Kind of Blue", Genre: "Jazz", Year: "1959", FileFormat: "FLAC"},
		{ID: "t2", Path: "/m/2.mp3", Title: "Blue Moon", Artist: "Bill Evans", Album: "Portrait", Genre: "Jazz", Year: "1960", FileFormat: "MP3"},
		{ID: "t3", Path: "/m/3.mp3", Title: "Autumn Leaves", Artist: "Cannonball", Album: "Somethin' Else", Genre: "Jazz", Year: "1958", FileFormat: "MP3"},
		{ID: "t4", Path: "/m/4.mp3", Title: "Night Train", Artist: "Oscar Peterson", Album: "Night Train", Genre: "Blues", Year: "1963", FileFormat: "MP3"},
	}
	a := testApp(tracks...)
	a.W, a.H = 100, 30
	a.activeTab = tabLocal
	a.searchInput = textinput.New()
	a.ids = []string{"t1", "t2", "t3", "t4", "missing"}
	a.activeOvl = overlayQueue
	a.cursor = 0
	cases := []struct {
		q    string
		want []string
	}{
		{"blue", []string{"t1", "t2"}},         // default: title/artist/album match
		{"a:kind", []string{"t1"}},             // album prefix
		{"s:bill", []string{"t2"}},             // artist prefix (excludes title match)
		{"t:blue", []string{"t1", "t2"}},       // title prefix
		{"g:jazz", []string{"t1", "t2", "t3"}}, // genre prefix
		{"y:1959", []string{"t1"}},             // year prefix
		{"f:flac", []string{"t1"}},             // format prefix
		{"a:9", nil},                           // no album match, missing track ignored
	}
	for _, tc := range cases {
		a.typeQueueQuery(tc.q)
		var got []string
		for i := 0; i < a.queueViewLen(); i++ {
			got = append(got, a.queueIDAt(i))
		}
		if strings.Join(got, ",") != strings.Join(tc.want, ",") {
			t.Errorf("queue query %q => %v, want %v", tc.q, got, tc.want)
		}
		// The filter clears back to the full queue on an empty query.
		a.typeQueueQuery("")
		if a.queueViewLen() != len(a.ids) {
			t.Errorf("queue query %q clear => view %d, want %d", tc.q, a.queueViewLen(), len(a.ids))
		}
	}
}
