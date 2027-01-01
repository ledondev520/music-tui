package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/lonsty/music-tui/internal/library"
)

func TestHandleInputActionDispatchesByScope(t *testing.T) {
	// scopeInputSearch → handleSearchAction: nav.bottom jumps the result cursor.
	a := testApp(
		library.Track{ID: "a", Title: "Alpha"},
		library.Track{ID: "b", Title: "Beta"},
		library.Track{ID: "c", Title: "Gamma"},
	)
	a.searchInput = textinput.New()
	a.activeOvl = overlaySearch
	a.handleInputAction(actionNavBottom, tea.KeyMsg{}, scopeInputSearch)
	if a.cursorPos != 2 {
		t.Fatalf("search nav.bottom cursorPos = %d, want 2", a.cursorPos)
	}

	// scopeInputAddTracks → handleAddTracksAction: nav.down advances addCursor.
	add := testApp(library.Track{ID: "x", Title: "X"}, library.Track{ID: "y", Title: "Y"})
	add.addInput = textinput.New()
	add.addingTracks = true
	add.addResults = []int{0, 1}
	add.addCursor = 0
	add.handleInputAction(actionNavDown, tea.KeyMsg{}, scopeInputAddTracks)
	if add.addCursor != 1 {
		t.Fatalf("add tracks nav.down addCursor = %d, want 1", add.addCursor)
	}
	// Unknown action forwards the key to the add-tracks input (an unfocused
	// bubbles textinput ignores typing, so focus it first).
	add.addInput.Focus()
	add.handleInputAction(actionPlay, runeMsg("q"), scopeInputAddTracks)
	if add.addInput.Value() != "q" {
		t.Fatalf("add tracks forwarded input = %q, want q", add.addInput.Value())
	}

	// scopeOverlayAddCreate → handleAddCreateAction: commit with blank name is
	// a no-op; cancel closes the overlay and clears the pending track.
	create := testApp()
	create.overlayCreating = true
	create.ovlNewTrackID = "x"
	create.nameInput = textinput.New()
	if cmd := create.handleInputAction(actionCreateAndAdd, tea.KeyMsg{}, scopeOverlayAddCreate); cmd != nil {
		t.Fatal("blank create name should return nil")
	}
	if !create.overlayCreating || create.ovlNewTrackID != "x" {
		t.Fatal("blank create name cleared state")
	}
	create.activeOvl = overlayAddToPlaylist
	create.handleInputAction(actionCancel, tea.KeyMsg{}, scopeOverlayAddCreate)
	if create.overlayCreating || create.ovlNewTrackID != "" || create.activeOvl != overlayNone {
		t.Fatalf("cancel state = creating %v id %q ovl %v", create.overlayCreating, create.ovlNewTrackID, create.activeOvl)
	}

	// scopeOverlaySettingsEdit → handleSettingsAction: cancel discards edits.
	set := testApp()
	set.settingsEditing = true
	set.musicDir = "/music"
	set.chip8Options = "--x"
	set.musicDirInput = textinput.New()
	set.musicDirInput.SetValue("/edited")
	set.settingsInput = textinput.New()
	set.settingsInput.SetValue("--y")
	set.handleInputAction(actionSettingsCancel, tea.KeyMsg{}, scopeOverlaySettingsEdit)
	if set.settingsEditing || set.musicDirInput.Value() != "/music" || set.settingsInput.Value() != "--x" {
		t.Fatalf("settings cancel: editing=%v dir=%q opts=%q", set.settingsEditing, set.musicDirInput.Value(), set.settingsInput.Value())
	}
	// Unknown action forwards to the active edit field.
	set.settingsEditing = true
	set.settingsActive = settingsFieldChipOpts
	set.settingsInput.Focus()
	set.handleInputAction(actionPlay, runeMsg("z"), scopeOverlaySettingsEdit)
	if set.settingsInput.Value() != "--xz" {
		t.Fatalf("settings forwarded input = %q, want --xz", set.settingsInput.Value())
	}

	// Non-input scope falls through to forwardToInput, which returns nil.
	if cmd := set.handleInputAction(actionPlay, runeMsg("z"), scopeGlobal); cmd != nil {
		t.Fatal("non-input scope should return nil")
	}
}

func TestIconPlayModeAllSets(t *testing.T) {
	restoreLangIcons(t)
	for _, tc := range []struct {
		set  iconSet
		want map[playMode]string
	}{
		{iconSetPlain, map[playMode]string{playModeSequential: "-", playModeLoop: "o", playModeSingle: "1", playModeRandom: "~", playModeWeighted: "w"}},
		{iconSetEmoji, map[playMode]string{playModeSequential: "→", playModeLoop: "↺", playModeSingle: "1", playModeRandom: "⇄", playModeWeighted: "⚖"}},
	} {
		setIconSet(tc.set)
		for m, want := range tc.want {
			if got := iconPlayMode(m); got != want {
				t.Errorf("iconPlayMode(%d) with set %d = %q, want %q", m, tc.set, got, want)
			}
		}
		if got := iconPlayMode(playMode(99)); got != "?" {
			t.Errorf("unknown play mode = %q, want ?", got)
		}
	}
}

func TestSettingsValueMultiLineFallsBackToLipgloss(t *testing.T) {
	val := "line one\nline two"
	for _, active := range []bool{false, true} {
		st := lipgloss.NewStyle().Foreground(lipgloss.Color(text))
		if active {
			st = st.Background(lipgloss.Color(surface0))
		}
		want := st.Render(val)
		if got := settingsValue(val, active); got != want {
			t.Errorf("active=%v multi-line settingsValue = %q, want %q", active, got, want)
		}
	}
}

func TestTickReturnsTickMsg(t *testing.T) {
	cmd := tick()
	if cmd == nil {
		t.Fatal("tick returned nil")
	}
	if _, ok := cmd().(tickMsg); !ok {
		t.Fatalf("tick msg = %T, want tickMsg", cmd())
	}
}

func TestTranslationFallbackPaths(t *testing.T) {
	restoreLangIcons(t)
	// Missing key in all languages returns the key itself.
	if got := T("no_such_translation_key"); got != "no_such_translation_key" {
		t.Fatalf("missing key = %q", got)
	}
	// A key missing from ZH falls back to the EN string.
	const key = "library_title"
	en, zh := translations[LangEN][key], translations[LangZH][key]
	delete(translations[LangZH], key)
	defer func() { translations[LangZH][key] = zh }()
	SetLang(LangZH)
	if got := T(key); got != en {
		t.Fatalf("fallback T(%q) = %q, want EN %q", key, got, en)
	}
	SetLang(LangEN)
	if got := T(key); got != en {
		t.Fatalf("EN T(%q) = %q, want %q", key, got, en)
	}
}

func TestLocalTrackListCtxDrilldownTitles(t *testing.T) {
	a := testApp(
		library.Track{ID: "a1", Title: "One", Artist: "A", AlbumArtist: "AA", Album: "Alpha"},
		library.Track{ID: "b1", Title: "Two", Artist: "B", AlbumArtist: "BB", Album: "Beta"},
	)
	a.drilldown = &groupRef{kind: libraryViewAlbums, key: "Alpha", ids: map[string]bool{"a1": true}}
	ctx := a.localTrackListCtx()
	title := ctx.HeaderTitle()
	if !strings.Contains(title, "Alpha") || !strings.Contains(title, T("hint_back")) {
		t.Fatalf("album drilldown title = %q, want album name and back hint", title)
	}
	a.drilldown = &groupRef{kind: libraryViewArtists, key: "BB", ids: map[string]bool{"b1": true}}
	ctx = a.localTrackListCtx()
	title = ctx.HeaderTitle()
	if !strings.Contains(title, "BB") {
		t.Fatalf("artist drilldown title = %q, want album artist", title)
	}
	// Drilldown whose ids match no track still returns the base title + hint.
	a.drilldown = &groupRef{kind: libraryViewAlbums, key: "Missing", ids: map[string]bool{"zzz": true}}
	title = a.localTrackListCtx().HeaderTitle()
	if !strings.Contains(title, T("hint_back")) {
		t.Fatalf("empty drilldown title = %q, want back hint", title)
	}
	// TrackAt is bounds-checked; PlayingPos resolves visible tracks.
	ctx = a.localTrackListCtx()
	if got := ctx.TrackAt(-1); got.ID != "" {
		t.Fatalf("TrackAt(-1) = %+v, want zero", got)
	}
	if got := ctx.TrackAt(99); got.ID != "" {
		t.Fatalf("TrackAt(99) = %+v, want zero", got)
	}
	if got := ctx.TrackAt(0); got.ID == "" {
		t.Fatal("TrackAt(0) returned zero track")
	}
	if pos := ctx.PlayingPos("b1"); pos < 0 || pos >= ctx.Count() {
		t.Fatalf("PlayingPos(b1) = %d out of range", pos)
	}
}

func TestApplyPlaylistFilterClearAndCursorRules(t *testing.T) {
	a := newPlaylistSearchApp()
	a.searchInput = textinput.New()
	// No filter active and blank input is a no-op.
	a.trackCursor = 2
	a.applyPlaylistFilter()
	if a.plFiltered != nil || a.trackCursor != 2 {
		t.Fatalf("idle filter changed state: filtered=%v cursor=%d", a.plFiltered, a.trackCursor)
	}
	// Filter to "blue": two matches, cursor at 0.
	a.searchInput.SetValue("blue")
	a.applyPlaylistFilter()
	if len(a.plFiltered) != 2 || a.trackCursor != 0 {
		t.Fatalf("filter blue = %v cursor %d", a.plFiltered, a.trackCursor)
	}
	// Selecting the second result and re-applying the same query keeps it.
	a.trackCursor = 1
	a.applyPlaylistFilter()
	if a.trackCursor != 1 {
		t.Fatalf("same query cursor = %d, want 1", a.trackCursor)
	}
	// Changing the query resets the cursor to the top of the new result set.
	a.searchInput.SetValue("m")
	a.applyPlaylistFilter()
	if len(a.plFiltered) != 3 || a.trackCursor != 0 {
		t.Fatalf("changed query = %v cursor %d, want 3 results at 0", a.plFiltered, a.trackCursor)
	}
	a.trackCursor = 2
	// Clearing input directly (query becomes blank) keeps the real track.
	a.searchInput.SetValue("")
	a.applyPlaylistFilter()
	if a.plFiltered != nil || a.plSearchQuery != "" {
		t.Fatalf("clear left filter: filtered=%v query=%q", a.plFiltered, a.plSearchQuery)
	}
	if got := a.plTracks[a.trackCursor].ID; got != "3" {
		t.Fatalf("cleared cursor = %q, want 3", got)
	}
	// Re-selecting a result and then clearing keeps that selection.
	a.searchInput.SetValue("blue")
	a.applyPlaylistFilter()
	a.trackCursor = 1
	// Clearing the input restores the full list and keeps the real track.
	a.searchInput.SetValue("")
	a.applyPlaylistFilter()
	if a.plFiltered != nil || a.plSearchQuery != "" {
		t.Fatalf("clear left filter: filtered=%v query=%q", a.plFiltered, a.plSearchQuery)
	}
	if got := a.plTracks[a.trackCursor].ID; got != "2" {
		t.Fatalf("cleared cursor = %q, want 2", got)
	}
	// A query matching nothing resets the cursor to 0.
	a.searchInput.SetValue("zzz")
	a.applyPlaylistFilter()
	if len(a.plFiltered) != 0 || a.trackCursor != 0 {
		t.Fatalf("no-match filter = %v cursor %d", a.plFiltered, a.trackCursor)
	}
}
