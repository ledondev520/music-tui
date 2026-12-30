# Proposal: optimize-center-block-single-pass

## Why

`centerBlock` horizontally pads the content into one builder, converts it
to a string, then builds a second builder for the vertical padding.  Every
caller (mini player, fullscreen player, overlays, empty states) pays for two
full copies of the block plus the intermediate string even though both
paddings are known from the line widths measured in the first scan.

## What Changes

- Compute the horizontal centring and vertical padding in one pass: when
  the block needs horizontal padding or vertical gaps, write directly into a
  single builder sized for the final output (top blank rows, each content
  line with left/right padding, bottom blank rows).
- Preserve the exact `lipgloss.Place` split rules (odd surplus: the extra
  space goes to the right for horizontal centring, top gets the extra row
  for vertical centring) and the behaviour when the content is wider or
  taller than the target.

## Impact

- No user-visible change; byte-identical output (covered by
  `center_block_test.go` and golden snapshots).
- Pure implementation optimisation (`skip_specs: true`).
