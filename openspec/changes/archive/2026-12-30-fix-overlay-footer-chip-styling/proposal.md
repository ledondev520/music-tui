# Proposal: fix-overlay-footer-chip-styling

## Why

`renderFooterChips` (and the help/info/overlay key chips) build their labels
with `ansiStyled("❮"+h.key+"❯", lavender, "", true)` and
`ansiStyled(" "+h.label+"  ", overlay0, "", false)` — three temporary strings
per chip per frame, and the help overlay's `renderBinding` concatenates
styling segments with `+` and `strings.Repeat`.  These are visible in the
overlay benchmarks and make the overlay frame cost grow with chip count.

## What Changes

- Write footer chips with a single builder using `writeStyled` for the key
  and label segments (keeping exact segment boundaries so TrueColor output is
  byte-identical; other profiles keep `ansiStyled`).
- In `renderHelpOverlay`'s `renderBinding`, build each row in a pre-sized
  builder: indent, key chip via `writeStyled`, padding via `writeSpaces`,
  label via `writeStyled`/`ansiStyled`, and truncate the label with
  `truncate` as before.

## Impact

- Capability: TUI overlay footer chips and help overlay rows.
- Pure implementation optimisation (`skip_specs: true`); golden snapshots
  must stay byte-identical.
