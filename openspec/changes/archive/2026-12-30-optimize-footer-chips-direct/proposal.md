# Proposal: optimize-footer-chips-direct

## Why

`renderFooterChips` writes every overlay footer chip through two
`writeStyled` calls (key chip and label), which for quantised profiles
concatenate parts; for TrueColor each call also re-checks the profile.  The
footer is rendered on every overlay frame, so the per-chip profile lookup
and variadic slice setup can be avoided by resolving the profile once and
writing the TrueColor/Ascii segments directly.

## What Changes

- Resolve the colour profile once in `renderFooterChips` and write the
  TrueColor key chip (bold lavender) and label (overlay0) segments with
  `writeStyledOpen`/reset directly, and plain text for Ascii; keep the
  existing `writeStyled` path for quantised profiles.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
