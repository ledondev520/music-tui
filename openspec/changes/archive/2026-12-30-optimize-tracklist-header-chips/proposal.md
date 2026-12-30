# Proposal: optimize-tracklist-header-chips

## Why

`renderSharedTrackList` builds the active-filter chip every frame with
`ansiStyled("  "+fmt.Sprintf(T("search_filter_active"), q), yellow, "", true)`
plus `" " + a.renderChip(actionClearFilter)` — allocating a `fmt.Sprintf`
result, an `ansiStyled` string, a concatenated chip, and the chip itself.  The
chip is displayed whenever a search filter is active (any non-empty query),
so with a persistent filter this happens every frame.

## What Changes

- Format the active-filter template via `splitCountTemplate`-style substitution
  without `fmt.Sprintf` when the template has a single `%s` placeholder.
- Write the active-filter chip directly into a small builder for TrueColor and
  Ascii profiles (styled prefix + template parts around the query + clear
  filter chip), keeping the legacy path for quantised profiles and non-simple
  templates.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
