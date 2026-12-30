# Proposal: optimize-lyric-rule-gradient-writer

## Why

`writeActiveLyricLine` and `writeBrowseCursorLine` build the left and right
gradient rules by calling `strings.Repeat("─", ruleLen)` and then
`gradientText(rule, ...)`, which converts the repeated rule into a string,
parses/selects the stops, and allocates a full builder for each side — four
allocations per decorated lyric row per frame.  `writeGradientRunes` already
writes gradient runes into a builder, so the rule gradient can be written
straight into a reusable scratch builder with a fixed number of '─' columns.

## What Changes

- Track a `writeGradientRuleN(sb *strings.Builder, n int, colors []string)`
  helper that writes n '─' runes with the gradient stops without creating
  the repeated rule string or a per-call gradient builder.
- Add a small per-App scratch builder (or a stack builder in the lyric
  writer) to build `leftRule`/`rightRule` once per decorated row and then
  append them; reuse the stops already selected for the rule palettes.

## Impact

- No user-visible change; byte-identical decorated lyric rows.
- Pure implementation optimisation (`skip_specs: true`).
