# Proposal: optimize-tracklist-count-format

## Why

`renderSharedTrackList` formats the header track-count annotation with
`fmt.Sprintf` on every frame.  When the playing track is visible the
template is `library_count_playing` ("N/M tracks"), otherwise `library_count`
("N tracks").  `fmt.Sprintf` allocates a fresh `[]any` argument slice plus
the formatted string each call.

## What Changes

- Add a small formatter that parses the localized count template once
  per frame (`splitCountTemplate` for single-`%d`, plus a dedicated helper
  for the two-number playing template) and builds the `"  " + text` string in
  one pre-sized builder with `writeIntBytes`.
- Fall back to `fmt.Sprintf` for templates that do not match the expected
  shape, so localized custom templates keep working unchanged.

## Impact

- No user-visible change; byte-identical header text.
- Pure implementation optimisation (`skip_specs: true`).
