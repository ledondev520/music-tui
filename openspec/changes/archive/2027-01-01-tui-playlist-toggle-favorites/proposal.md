# Proposal: tui-playlist-toggle-favorites

## Why

The TUI can toggle Favorites for the selected track (`L` on track lists and
overlays) and for a whole duplicate or listening-stats group, and the CLI
now favorites or unfavorites a whole playlist.  The playlist list still has
no shortcut to favorite or unfavorite every track of the selected playlist
in one press, which is a common library-curation step (turn a curated
playlist into Favorites, or clear Favorites built from a playlist).

## What Changes

- Bind `L` (`library.like`) in the playlist list scope (`playlist.list`)
  with group-toggle semantics for the selected playlist: if any track of
  the playlist is already in Favorites, remove every favorited track of that
  playlist (`Unfavorited N tracks`); otherwise add every track of the
  playlist (`Favorited N tracks`).  Counts reflect only membership changes.
- The playlist list counts and favorite markers refresh after the toggle;
  an empty playlist is a no-op with no status change.
- The playlist track list keeps `L` as single-track like, consistent with
  the Local tab.
- New i18n status strings in EN and ZH; regenerate golden help and README
  key tables; tests for both toggle directions and list refresh.
