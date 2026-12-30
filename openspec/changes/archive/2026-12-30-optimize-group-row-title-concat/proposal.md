# Proposal: optimize-group-row-title-concat

## Why

The group list row loop (Albums / Artists views) computes the profile name
inside every visible row (`switch lipgloss.ColorProfile().Name()`), and the
overflow branch joins `title + " · " + sub` with string concatenation before
`fitWidth` and concatenates `iconCol + mid + countStr` before `ansiStyled`.
Hoisting the profile name and avoiding the intermediate concatenations where
the row fits the direct path is a cheap win on group-heavy libraries.

## What Changes

- Hoist `profile := lipgloss.ColorProfile().Name()` out of the row loop in
  `renderGroupList`.
- Precompute the `preW`, `sufW` widths of the count template once before the
  loop (they do not depend on the row).
- Write fitting rows directly (already done) with the hoisted profile; keep
  the fallback branches unchanged.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
