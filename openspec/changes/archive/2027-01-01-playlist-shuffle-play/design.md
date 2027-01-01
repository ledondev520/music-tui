# Design: playlist-shuffle-play

- `keymap.go`: new `actionPlaylistShufflePlay ActionID = "playlist.shuffle_play"`,
  bound to `S` in `scopePlaylistList` (groupPrimary, short rank 88), label key
  `hint_shuffle_play`, desc key `action_shuffle_play_playlist`.
- `keys_playlist.go` `handlePlaylistListAction`: new case calls
  `a.cmdShufflePlayPlaylist(pl.ID)` which loads tracks via
  `st.GetPlaylistTracks(pl.ID)`; when empty returns `playlistPlayMsg{err: ...}`
  same as `cmdPlayPlaylist`; otherwise copies, shuffles with `playlistShuffleRand`
  (Fisher-Yates from the end), returns `playlistPlayMsg{tracks: shuffled,
  startPos: 0}`.
- i18n EN "Shuffle play" / "Play playlist in shuffled order", ZH "随机播放" /
  "随机顺序播放歌单".
- Regenerate golden help files after go generate and gofmt.
- Test file `internal/tui/playlist_shuffle_play_test.go`.
