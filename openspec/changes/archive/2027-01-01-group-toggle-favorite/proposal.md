# Proposal: group-toggle-favorite

## Why

The TUI toggles Favorites for a whole duplicate group and listening-stats
group with `L`, and the playlist list toggles Favorites for a whole playlist
with `L`.  The album / artist group view is the remaining list layer where
`L` still likes only the first track of the selected group, which is
inconsistent with the group-level actions it already offers (`a` adds the
whole group to a playlist, `I`/`H` queue the whole group, `P` plays it).

## What Changes

- In the album / artist group view, `L` (`library.like`) toggles Favorites
  for every library track in the selected group using the same rule as other
  group toggles: if any member is favorited, remove every favorited member
  (`Unfavorited N tracks` / `已取消收藏 N 首曲目`); otherwise add every member
  (`Favorited N tracks` / `已收藏 N 首曲目`).  Only membership changes are
  counted; the favorite row markers and the Favorites playlist refresh.
- Track-list level `L` remains single-track like; playlists keep their whole
  playlist toggle in the playlist list.
