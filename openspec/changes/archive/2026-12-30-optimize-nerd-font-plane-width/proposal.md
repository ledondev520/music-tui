# Proposal: optimize-nerd-font-plane-width

## Why

Nerd Font icons in the supplementary private-use areas (U+F0000–U+FFFFD,
U+100000–U+10FFFD) — used by the default icon set for every tab, control
button and status chip — still fail `narrowSingleWidthRune` and make every
string containing an icon (most header, control, status and tab rows) fall
back to `ansi.StringWidth`'s grapheme iteration.  CPU profiles show
`ansi.stringWidth` still taking ~11% of `BenchmarkViewNormal10K` time.

## What Changes

- Accept the two supplementary private-use planes in `narrowSingleWidthRune`
  (verified against `ansi.StringWidth` like the BMP private-use range), so
  rows with Nerd Font icons measure without grapheme iteration.

## Impact

- No user-visible change; identical width results.
- Pure implementation optimisation (`skip_specs: true`); golden snapshots
  unchanged.
