# Proposal: optimize-settings-overlay-styles

## Why

The settings overlay still renders every label and value through
`lipgloss.Style.Render` (selected rows additionally through
`Style.Width(lineW).Render(line)`), which is the heaviest remaining lipgloss
path in the overlay family.  All other overlays already emit SGR directly via
`ansiStyled` and render their boxes directly.

## What Changes

- Render the settings overlay labels, values and selected-row highlight with
  `ansiStyled` directly, matching lipgloss' output byte-for-byte in
  TrueColor (and deferring to lipgloss for other colour profiles).
- Remove the pre-declared `styleSettings*` / `styleOverlayKey` /
  `styleOverlayValue` styles once unused.

## Impact

- Affected capability: TUI settings overlay rendering.
- Pure implementation optimisation: no user-visible behaviour change, no
  spec delta (`skip_specs: true`).
- Golden snapshots must remain identical.
