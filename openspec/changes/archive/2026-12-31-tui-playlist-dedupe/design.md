# Design
- Add `actionPlaylistDedupe ActionID = "playlist.dedupe"` binding `D` in `scopePlaylistTracks` with `hint_dedupe`, `action_playlist_dedupe`, rank 36.
- Shared TUI helper `dedupePlaylistTracksOrder(tracks []library.Track) (kept []library.Track, removed int)` using `library.DuplicateIdentity` and `library.QualityOf` — same algorithm as CLI `dedupePlaylistTracks`.
- Handler in `context_playlist.go` case actionPlaylistDedupe: compute kept; if removed==0 return true,nil; snapshot undoRemove{kind: undoKindOrder, playlistID, order: old ids, target: kept ids, cursorID: current}; clear filter; set plTracks=kept; recalc total dur; reset cursor to first kept (or keep cursorID if present); status `fmt.Sprintf(T("playlist_deduped"), removed, name)`; return a.cmdReorderPlaylist(pl.ID, target).
- i18n: `action_playlist_dedupe` ("Remove duplicate playlist tracks" / "移除重复歌单曲目"), `playlist_deduped` ("Removed %d duplicate tracks from %s" / "已从 %s 移除 %d 条重复曲目").
