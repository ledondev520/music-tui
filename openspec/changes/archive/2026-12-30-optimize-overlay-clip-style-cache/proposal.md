# Proposal: optimize-overlay-clip-style-cache

## Why

`renderScrollableOverlayLazy` constructs a fresh `lipgloss.NewStyle().MaxWidth(innerW)`
closure on every overlay frame just to clip overlong rows.  The clip style
is only needed when a row exceeds `innerW` or contains control characters,
and can be built lazily once per frame only if required, avoiding the
lipgloss style value construction and closure capture on the common path
where all rows fit.

## What Changes

- Replace the eager `clipStyle`/`clipRow` closure with a lazy helper that
  only builds the `MaxWidth` style when a row actually needs clipping.
- Keep `clipOverlayRow` behaviour identical.

## Impact

- No user-visible change; byte-identical output.
- Pure implementation optimisation (`skip_specs: true`).
