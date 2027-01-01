# Proposal: playlist-shuffle-play

## Why

Playlist list supports `P` to play the selected playlist from its first track,
and the playlist track view supports `S` to shuffle the persisted order, but
there is no way to play a playlist once in shuffled order without mutating the
saved playlist.  Mature players offer non-destructive "shuffle play".

## What Changes

- Bind `S` in the playlist list scope to a new action `playlist.shuffle_play`:
  loads the selected playlist's tracks, shuffles a copy with the shared
  Fisher-Yates helper (`playlistShuffleRand`, injectable in tests), and plays
  the shuffled order from the first track through the existing
  `playlistPlayMsg` path — the saved playlist order is never modified.
- Empty playlist or empty/missing selection is a no-op; filtered list cursor
  resolves to the real selected playlist.
- Help overlay and README key tables regenerate via `go generate ./...`; EN/ZH
  labels/descriptions added; tests cover binding resolution, shuffled play
  order (deterministic rand), persisted order unchanged and empty playlist.
