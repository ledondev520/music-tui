# Design

- Add `searchPromptW int` and `searchPromptIcons iconSet` fields on `App`.
  A small helper `a.searchPromptWidth()` returns the cached width when the
  icon set matches and recomputes `strWidth(ansiStyled(iconSearch()+" ",
  yellow, "", true))` otherwise.
- `localTrackListCtx`'s `HeaderTitle` closure calls the helper.  The
  resulting promptW is passed to `staticLibraryHeaderTitle` unchanged, so
  cache keys and output stay identical.
- Note: `strWidth` is profile-independent for SGR-styled text (escape
  sequences count zero), so the cached width is valid across profiles for a
  given icon set.
