# Proposal: optimize-textinput-value-hide

## Why

`bubbles/textinput.Model.Value()` allocates a copy of its internal
`[]rune` buffer on each call (`string(m.value)`).  The shared track list
calls `strings.TrimSpace(a.searchInput.Value())` every frame just to test
whether the query is empty and to build the filter chip; the add-tracks
panel similarly calls `a.addInput.Value()` every frame when sizing the
input.  When the search input is empty (the common case) the allocation
still happens.

## What Changes

- Add a cheap `searchInputText()` helper that checks `a.searchInput.Value()`
  only when needed?  Compare options: expose `len(a.searchInput.Value())` —
  still allocates.  textinput has no accessor for rune length without
  Value().  Instead cache the trimmed query on the App after applyFilter
  and reuse it?  That was attempted before (optimize-search-value-cache)
  and broke tests that set the value directly without applyFilter.
- Alternative: check the cursor/placeholder state?  Not reliable.
- Keep it simple: avoid the *second* Value() call per frame (filter chip
  path calls Value() once, empty-state check another).  In
  `renderSharedTrackList` compute `query := strings.TrimSpace(a.searchInput.Value())`
  once before the header branch and reuse it for the filter chip and the
  empty-state check.

## Impact

- No user-visible change; byte-identical output.
- Pure implementation optimisation (`skip_specs: true`).
