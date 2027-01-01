package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"

	"github.com/lonsty/music-tui/internal/audio"
)

// keyHint is one generated chip. Physical key names never appear outside the
// registry; renderers only use keyHint.key.
type keyHint struct {
	key    string
	label  string
	action ActionID
	slot   int
	pinned bool
	w      int // cached rendered width (0 = compute on demand)
}

type helpSection struct {
	title string
	rows  []keyHint
}

// shortSlots is the fixed six-slot T1 template. Slot 0/1/5 are pinned; narrow
// terminals drop slots 4, 3, 2 in that order.
var shortSlots = map[Scope][]ActionID{
	scopeLocalTracks:    {actionHelp, actionPlay, actionNavDown, actionNext, actionSearch, actionQuit},
	scopeGroup:          {actionHelp, actionDrillDown, actionNavDown, actionNext, actionViewAlbums, actionQuit},
	scopePlaylistList:   {actionHelp, actionOpenPlaylist, actionNavDown, actionNext, actionSearch, actionQuit},
	scopePlaylistTracks: {actionHelp, actionPlay, actionNavDown, actionNext, actionPlaylistRemove, actionPlaylistBack},
	scopeFullscreen:     {actionHelp, actionPause, actionBrowseDown, actionSeekForward, actionOffsetLater, actionFullscreen},
}

// footerSlots is the T2 template. The cancel action is always last.
var footerSlots = map[Scope][]ActionID{
	scopeOverlayQueue:          {actionQueuePlaySel, actionQueueMoveDown, actionQueueRemove, actionQueueClose},
	scopeOverlayRecent:         {actionReplayPlaySel, actionQueueAppend, actionReplayRemove, actionReplayClear, actionReplayClose},
	scopeOverlayTopPlayed:      {actionTopPlayedPlaySel, actionQueueAppend, actionLike, actionTopPlayedClear, actionTopPlayedClose},
	scopeOverlayDuplicates:     {actionDuplicatesPlaySel, actionDuplicatesQueueAppend, actionDuplicatesClose},
	scopeOverlayListeningStats: {actionListeningStatsPlaySel, actionListeningStatsQAppend, actionListeningStatsClose},
	scopeOverlayAddList:        {actionConfirm, actionPlaylistNew, actionCancel},
	scopeOverlayAddCreate:      {actionCreateAndAdd, actionCancel},
	scopeConfirm:               {actionDeleteConfirm, actionCancel},
	scopeInputName:             {actionCommitName, actionCancel},
	scopeInputAddTracks:        {actionAddTracksToggle, actionAddTracksToggleAll, actionCancel},
	scopeInputSearch:           {actionSearchPlay, actionSearchCancel},
	scopeOverlaySettingsBrowse: {actionSettingsEdit, actionSettingsClose},
	scopeOverlaySettingsEdit:   {actionSettingsCommit, actionSettingsCancel},
	scopeOverlayHelp:           {actionOverlayScroll, actionHelpClose, actionCancel},
	scopeOverlayInfo:           {actionOverlayScroll, actionInfoClose, actionCancel},
	scopeFullscreen:            {},
	scopeLocalTracks:           {},
	scopePlaylistTracks:        {},
	scopePlaylistList:          {},
	scopeGroup:                 {},
}

// playbackDisplayState hides the transient Stopped frame during a track
// change, so the status chip and the primary hint agree.
func (a *App) playbackDisplayState() audio.State {
	if a.framePlayback.state == audio.StateStopped && a.currentTrack != nil {
		return audio.StatePlaying
	}
	return a.framePlayback.state
}

func hintFor(a *App, action ActionID, slot int, pinned bool) (keyHint, bool) {
	bd, ok := registry.bindingFor(action)
	if !ok {
		return keyHint{}, false
	}
	if bd.Enabled != nil && !bd.Enabled(a) {
		return keyHint{}, false
	}
	labelKey := bd.LabelKey
	switch {
	case action == actionPause && a.playbackDisplayState() == audio.StatePaused:
		labelKey = "hint_resume"
	case action == actionRightPanel && a.rightMode == rightPanelLyrics:
		labelKey = "hint_player"
	case action == actionCollapse && a.rightCollapsed:
		labelKey = "hint_expand"
	}
	label := T(labelKey)
	return keyHint{
		key:    bd.ShortKey,
		label:  label,
		action: action,
		slot:   slot,
		pinned: pinned,
		w:      1 + strWidth(bd.ShortKey) + 1 + 1 + strWidth(label) + 1,
	}, true
}

func (a *App) shortHints(s Scope) []keyHint {
	slots, ok := shortSlots[s]
	if !ok {
		return nil
	}
	out := a.hintsScratch[:0]
	for i, action := range slots {
		if action == "" {
			continue
		}
		// Primary slot follows playback state only where the slot is a play
		// action; group and playlist-list slots keep their own primary action.
		if i == 1 && (s == scopeLocalTracks || s == scopePlaylistTracks) {
			if a.playbackDisplayState() == audio.StatePlaying || a.playbackDisplayState() == audio.StatePaused {
				action = actionPause
			}
		}
		h, ok := hintFor(a, action, i, i == 0 || i == 1 || i == 5)
		if ok {
			out = append(out, h)
		}
	}
	return out
}

func (a *App) footerHints(s Scope) []keyHint {
	actions, ok := footerSlots[s]
	if !ok {
		return nil
	}
	if s == scopeOverlayQueue {
		switch len(a.ids) {
		case 0:
			actions = []ActionID{actionQueueClose}
		case 1:
			actions = []ActionID{actionQueuePlaySel, actionQueueRemove, actionQueueClose}
		}
	}
	if s == scopeOverlayRecent && len(a.recentTracks) == 0 {
		actions = []ActionID{actionReplayClose}
	}
	if s == scopeOverlayTopPlayed && len(a.tpEntries) == 0 {
		actions = []ActionID{actionTopPlayedClose}
	}
	if s == scopeOverlayDuplicates && len(a.dupGroups) == 0 {
		actions = []ActionID{actionDuplicatesClose}
	}
	if s == scopeOverlayListeningStats && len(a.lsStats.TopTracks) == 0 {
		actions = []ActionID{actionListeningStatsClose}
	}
	out := a.footerScratch[:0]
	for i, action := range actions {
		h, ok := hintFor(a, action, i, i == len(actions)-1)
		if ok {
			out = append(out, h)
		}
	}
	return out
}

// dropShortHints removes non-pinned chips until the rendered width fits.
// It compacts the (scratch-backed) input slice in place, so it does not
// allocate.
func dropShortHints(hints []keyHint, hintWidth func(keyHint) int, available int) []keyHint {
	total := 0
	for _, h := range hints {
		total += hintWidth(h)
	}
	if total <= available {
		return hints
	}
	// Walk from the end: the original loop drops the rightmost non-pinned
	// chip until the total fits.  Mark those indices in a stack bitset, then
	// compact the kept chips forward to preserve their order.
	var dropMask [64]bool
	var dropped map[int]bool
	markDropped := func(i int) {
		if i < len(dropMask) {
			dropMask[i] = true
		} else {
			if dropped == nil {
				dropped = make(map[int]bool)
			}
			dropped[i] = true
		}
	}
	isDropped := func(i int) bool {
		if i < len(dropMask) {
			return dropMask[i]
		}
		return dropped[i]
	}
	for i := len(hints) - 1; i >= 0 && total > available; i-- {
		if hints[i].pinned {
			continue
		}
		total -= hintWidth(hints[i])
		markDropped(i)
	}
	n := 0
	for i := range hints {
		if isDropped(i) {
			continue
		}
		hints[n] = hints[i]
		n++
	}
	return hints[:n]
}

func hintWidth(h keyHint) int {
	if h.w > 0 {
		return h.w
	}
	return 1 + strWidth(h.key) + 1 + 1 + strWidth(h.label) + 1
}

func (a *App) helpSections(current Scope) []helpSection {
	seen := map[ActionID]bool{}
	collect := func(scopes ...Scope) []keyHint {
		var rows []keyHint
		for _, s := range scopes {
			for _, bd := range registry.sortedBindings(s, a) {
				if seen[bd.Action] || mediaActions[bd.Action] {
					continue
				}
				seen[bd.Action] = true
				rows = append(rows, keyHint{key: bd.DisplayKey, label: T(bd.DescKey), action: bd.Action})
			}
		}
		return rows
	}

	var media []keyHint
	for _, bd := range registry.sortedBindings(scopeGlobal, a) {
		if mediaActions[bd.Action] {
			media = append(media, keyHint{key: bd.DisplayKey, label: T(bd.DescKey), action: bd.Action})
		}
	}
	return []helpSection{
		{T("help_section_current"), collect(current)},
		{T("help_section_global"), collect(scopeGlobal)},
		{T("help_section_local"), collect(scopeLocalTracks, scopeTracklist, scopeLocalGroups, scopeGroup)},
		{T("help_section_playlist"), collect(scopePlaylistList, scopePlaylistTracks, scopeOverlayAddList, scopeOverlayAddCreate)},
		{T("help_section_media"), media},
	}
}

// mediaActions limits the last help section to media-key bindings.
var mediaActions = map[ActionID]bool{
	actionMediaPlay: true, actionMediaStop: true, actionMediaNext: true,
	actionMediaPrev: true, actionMediaVolDown: true, actionMediaVolUp: true,
}

// helpSectionsRendered applies media filtering and removes empty sections.
func (a *App) helpSectionsRendered(current Scope) []helpSection {
	sections := a.helpSections(current)
	var out []helpSection
	for _, s := range sections {
		if len(s.rows) > 0 {
			out = append(out, s)
		}
	}
	return out
}

// ReadmeKeyTables renders the generated README block. The generator sets LangZH
// before calling it.
func ReadmeKeyTables() string {
	var sb strings.Builder
	scopes := []struct {
		title  string
		scopes []Scope
	}{
		{"全局 / Global", []Scope{scopeGlobal}},
		{"普通模式 / Normal", []Scope{scopeLocalTracks, scopeTracklist}},
		{"分组视图 / Groups", []Scope{scopeGroup, scopeLocalGroups}},
		{"歌单列表 / Playlists", []Scope{scopePlaylistList}},
		{"歌单曲目 / Playlist tracks", []Scope{scopePlaylistTracks, scopeTracklist}},
		{"添加到歌单浮层 / Add to playlist", []Scope{scopeOverlayAddList}},
		{"全屏 / Fullscreen", []Scope{scopeFullscreen}},
		{"搜索输入 / Search input", []Scope{scopeInputSearch}},
		{"队列浮层 / Queue", []Scope{scopeOverlayQueue}},
		{"最近播放 / Recent", []Scope{scopeOverlayRecent}},
		{"最常播放 / Top played", []Scope{scopeOverlayTopPlayed}},
		{"重复曲目 / Duplicates", []Scope{scopeOverlayDuplicates}},
		{"收听统计 / Listening stats", []Scope{scopeOverlayListeningStats}},
		{"设置浏览 / Settings browse", []Scope{scopeOverlaySettingsBrowse}},
		{"设置编辑 / Settings edit", []Scope{scopeOverlaySettingsEdit}},
	}
	for _, s := range scopes {
		fmt.Fprintf(&sb, "### %s\n\n| 键 | 功能 |\n|----|------|\n", s.title)
		seen := map[string]bool{}
		for _, scope := range s.scopes {
			for _, bd := range registry.sortedBindings(scope, nil) {
				if seen[bd.DisplayKey] {
					continue
				}
				seen[bd.DisplayKey] = true
				fmt.Fprintf(&sb, "| `%s` | %s |\n", bd.DisplayKey, T(bd.DescKey))
			}
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

// currentContextScope derives the underlying page even while an overlay is
// open, so the help overlay can show the correct current-context section.
func (a *App) currentContextScope() Scope {
	if a.currentView == viewFullscreen {
		return scopeFullscreen
	}
	if a.activeTab == tabPlaylist {
		if a.depth == playlistDepthTracks {
			return scopePlaylistTracks
		}
		return scopePlaylistList
	}
	if a.view != libraryViewTracks {
		return scopeGroup
	}
	return scopeLocalTracks
}

// keyBindingFor exposes one binding for tests and the README generator.
func keyBindingFor(action ActionID) (key.Binding, bool) {
	bd, ok := registry.bindingFor(action)
	if !ok {
		return key.Binding{}, false
	}
	return registry.keyBinding(bd, nil), true
}
