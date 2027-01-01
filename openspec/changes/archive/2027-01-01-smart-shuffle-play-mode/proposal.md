# Proposal: smart-shuffle-play-mode

## Why

Play modes offer sequential, loop, single and random shuffle. Mature players
(Spotify Smart Shuffle, Apple Music Play Next weighting, YouTube Music
radio, foobar2000 Shuffle (album)) add a *smart* order that mixes in new or
favourite tracks instead of a uniform walk through every file. A lightweight,
fully offline variant fits this local player: a **Weighted** mode that picks
the next track by a score built from the track's cumulative play count and
whether it is a favourite (heavy rotation stays likely, unplayed tracks get
a baseline chance, favourites get a boost), with recency avoidance so the
same track is not repeated back-to-back.

Reference: Spotify Smart Shuffle keeps familiar favourites in the mix while
introducing new tracks; Apple Music's "Play Next" inserts suggestions by
affinity. Weighted selection by play count + favourite is the simplest
offline approximation.

## What Changes

- New `playModeWeighted` play mode (5th in the `m` cycle, after random):
  next track chosen at random from the visible list weighted by
  `1 + playCount + 3*favourite`; the track that just played is excluded
  when more than one candidate exists; a fresh draw happens on each step
  (no fixed shuffle permutation), advancing through the visible filtered
  list.
- Play counts are loaded once when the overlay/app becomes weighted (async
  `PlayStatEntry` list via `TopPlayedTracks` + favourites set via
  `FavoritesPlaylistID` tracks); when stats are not loaded yet the weight is
  `1 + 3*favourite`. Failure/auto-advance path and `nextUntriedCandidate`
  honour weighted by delegating to the same picker.
- Status-bar icon (`󰒝`-like Nerd Font `󰈊`? use `⚖`/`~` fallback), localized
  status message `Weighted` / `加权随机`, persisted `play_mode` value 4,
  and README/spec updates.

## Impact

- `internal/tui/model.go`, `internal/tui/actions_playback.go`,
  `internal/tui/update.go`, `internal/tui/icons.go`, `internal/tui/i18n.go`,
  `internal/tui/state.go`, `internal/tui/actions_settings.go`? (settings
  Mode not settable from panel), `README.md`, tests and specs.
