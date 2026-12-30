package tui

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
)

// playlistTrackCtx returns the TrackListContext for the Playlist tab's track
// level (depth == playlistDepthTracks).  It re-uses the shared track-list
// engine so that every shared registry action works identically inside
// a playlist without any extra code.
func (a *App) playlistTrackCtx() TrackListContext {
	if a.playlistCtxReady {
		return a.cachedPlaylistCtx
	}
	a.playlistCtxReady = true
	a.cachedPlaylistCtx = TrackListContext{
		// ── Data ─────────────────────────────────────────────────────────
		Count: func() int {
			return a.playlistViewLen()
		},
		TrackAt:    a.playlistTrackAt,
		CursorPos:  &a.trackCursor,
		PlayingPos: a.playlistPlayingPos,
		PageSize:   a.trackPageSize,

		// ── Rendering ────────────────────────────────────────────────────
		HeaderTitle: func() string {
			pl := a.currentPlaylist()
			return ansiStyled(
				iconWithSpace(iconPlaylist())+T("playlist_header")+
					breadcrumbSep()+a.playlistDisplayName(pl), lavender, "", true)
		},
		HeaderRight: func() string {
			return ansiStyled(" "+T("playlist_back_hint"), overlay0, "", false)
		},
		// Enable marquee so the selected track row scrolls just like Local tab.
		UseMarquee:    true,
		ShowSearchBar: true,

		// ── Key callbacks ─────────────────────────────────────────────────
		OnEnter: func(a *App, pos int) tea.Cmd {
			pl := a.currentPlaylist()
			// pos is a position in the displayed (possibly filtered) view; the
			// play command loads the full playlist and starts at the real index.
			if real := a.playlistIndexOf(pos); real >= 0 {
				return a.cmdPlayPlaylist(pl.ID, real)
			}
			return nil
		},
		OnExtraKeys: func(a *App, action ActionID, msg tea.KeyMsg) (bool, tea.Cmd) {
			switch action {
			case actionPlaylistRemove:
				// Remove cursor track from the playlist and arm undo.
				if t, realIdx, ok := a.playlistCursorTrackInfo(); ok {
					pl := a.currentPlaylist()
					a.undoRemove = &undoRemove{
						playlistID: pl.ID,
						trackID:    t.ID,
						position:   realIdx,
						title:      t.DisplayTitle(),
						expiresAt:  time.Now().Add(playlistUndoWindow),
					}
					a.statusMsg = fmt.Sprintf(T("playlist_removed_detail"), t.DisplayTitle())
					a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
					return true, a.cmdRemoveTrackFromPlaylist(pl.ID, t.ID)
				}
				return true, nil
			case actionPlaylistUndo:
				undo := a.undoRemove
				// Undo is scoped to the playlist where the removal happened:
				// restoring into another playlist would silently edit a
				// playlist the user is no longer looking at.
				cur := a.currentPlaylist().ID
				if undo == nil || time.Now().After(undo.expiresAt) ||
					(cur != "" && undo.playlistID != cur) {
					a.undoRemove = nil
					a.statusMsg = T("undo_expired")
					a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
					return true, nil
				}
				a.undoRemove = nil
				a.statusMsg = fmt.Sprintf(T("undo_restored"), undo.title)
				a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
				return true, a.cmdInsertTrackAt(undo.playlistID, undo.trackID, undo.position)
			case actionPlaylistMoveDown, actionPlaylistMoveUp:
				delta := 1
				if action == actionPlaylistMoveUp {
					delta = -1
				}
				t, realIdx, ok := a.playlistCursorTrackInfo()
				next := realIdx + delta
				if !ok || next < 0 || next >= len(a.plTracks) {
					return true, nil
				}
				pl := a.currentPlaylist()
				if a.plFiltered == nil {
					a.trackCursor = next
					a.syncPlaylistTrackMarquee()
				}
				return true, a.cmdMoveTrack(pl.ID, t.ID, delta)
			case actionPlaylistShuffle:
				pl := a.currentPlaylist()
				if pl.ID == "" || len(a.plTracks) <= 1 {
					return true, nil
				}
				if a.plFiltered != nil {
					a.clearPlaylistSearch(false)
				}
				a.trackCursor = 0
				a.statusMsg = fmt.Sprintf(T("playlist_shuffled"), len(a.plTracks))
				a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
				return true, a.cmdShufflePlaylist(pl.ID)
			case actionPlaylistSort:
				pl := a.currentPlaylist()
				if pl.ID == "" || len(a.plTracks) == 0 {
					return true, nil
				}
				prevID := ""
				if t, ok := a.playlistCursorTrack(); ok {
					prevID = t.ID
				}
				next := library.NextSortOrder(a.plSortOrder)
				a.plSortOrder = next
				if a.plFiltered != nil {
					a.clearPlaylistSearch(false)
				}
				sorted := append([]library.Track(nil), a.plTracks...)
				library.SortTracks(sorted, next)
				a.plTracks = sorted
				if prevID != "" {
					if pos := a.playlistRealPos(prevID); pos >= 0 {
						a.trackCursor = pos
					}
				}
				a.clampPlaylistTrackCursor()
				a.syncPlaylistTrackMarquee()
				ids := make([]string, len(sorted))
				for i := range sorted {
					ids[i] = sorted[i].ID
				}
				a.statusMsg = fmt.Sprintf(T("sort_status"), sortOrderLabel(next))
				a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
				return true, a.cmdSortPlaylist(pl.ID, ids)
			case actionPlaylistAddTrack:
				// Open inline add-tracks search panel.
				a.addingTracks = true
				a.addDelta = make(map[string]int)
				a.addInput.SetValue("")
				cmd := a.addInput.Focus()
				a.applyAddFilter()
				a.addCursor = 0
				return true, cmd
			}
			return false, nil
		},
		OnEsc: func(a *App) {
			// Return to the playlist list level; leaving the level also drops
			// any playlist-scoped search filter.
			a.clearPlaylistSearch(false)
			a.depth = playlistDepthList
			// Sync the playlist row marquee so the selected row
			// shows the correct playlist name immediately.
			a.syncPlaylistRowMarquee()
		},
		SyncMarquee: func(a *App) {
			// Update mqRow from the playlist track under the cursor,
			// NOT from filteredIdxs[cursorPos] which belongs to the Local tab.
			a.syncPlaylistTrackMarquee()
		},
		LikeTarget: func(a *App) *library.Track {
			// Like the track under the cursor, consistent with Local tab.
			if t, ok := a.playlistCursorTrack(); ok {
				return &t
			}
			return nil
		},

		EmptyMsg:   "playlist_tracks_empty",
		EmptyHints: []ActionID{actionPlaylistAddTrack},
	}
	return a.cachedPlaylistCtx
}
