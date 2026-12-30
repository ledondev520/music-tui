# Proposal: optimize-lyrics-scroll-row-profile

## Why

`renderLyricsScroll` calls `writeStyledCenteredLineW` for every
non-active visible lyric row; that helper re-queries
`lipgloss.ColorProfile().Name()` on each row (which takes the renderer's
RWMutex).  The profile is constant for the whole frame, so it can be
resolved once in the row loop and passed to a profile-aware variant.

## What Changes

- Add `writeStyledCenteredLineProfile(sb, text, textW, w, colour, bold, profile)`
  used by the `renderLyricsScroll` loop; keep `writeStyledCenteredLineW`
  as a wrapper resolving the profile once for external callers.

## Impact

- No user-visible change; byte-identical output.
- Pure implementation optimisation (`skip_specs: true`).
