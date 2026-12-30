# Proposal: optimize-selected-row-direct-write

## Why

In `renderSharedTrackList`, the selected row rendered with the row marquee
still builds an intermediate right-column string (`trackRightColText` +
`fitWidthLeft`), a full `rowMidText` string that is discarded when the
marquee renders it, and a `Marquee.Render` padded string before passing
all three to `writeStyled`.  The common TrueColor/Ascii case where the
selected marquee text fits can be written straight into the panel builder.

## What Changes

- Add `writeSelectedMarqueeRow(sb, icon, m, t, midW, rightW) bool` that
  emits the complete selected row (style prefix, icon, left-padded marquee
  text, right-aligned format/duration, reset) directly when the profile is
  TrueColor or Ascii and the marquee text fits without tabs/CRs; otherwise
  returns false and keeps the legacy path.
- Use it in `renderSharedTrackList` for the `isSelected && !isPlaying`
  marquee case, skipping `trackRightColText`, `fitWidthLeft`, `rowMidText`
  and `Marquee.Render` for that row.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
