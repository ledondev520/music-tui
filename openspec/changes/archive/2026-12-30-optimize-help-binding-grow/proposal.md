# Proposal: optimize-help-binding-grow

## Why

`renderHelpOverlay`'s per-binding row builder grows to
`2 + chipW + pad + 2 + len(action) + 32`, where `chipW` counts only the
visible key-chip width.  In TrueColor the key chip adds ~40 bytes of SGR
sequences per row, so tall help overlays can reallocate the builder.
Reserving the actual escape overhead in the initial `Grow` avoids the
reallocation.

## What Changes

- Increase the help binding row builder growth to account for the
  TrueColor SGR sequences (`len(h.key)*0 + 48` bytes of escape overhead in
  addition to the visible text).

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
