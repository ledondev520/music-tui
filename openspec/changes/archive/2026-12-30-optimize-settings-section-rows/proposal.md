# Proposal: optimize-settings-section-rows

## Why

`renderSettingsOverlay` builds each section header line via
`sectionLabel`: `ansiStyled("── "+label+" "+strings.Repeat("─", fill),
overlay0, "", false)` — allocating the repeated rule string and the
concatenated header every frame (three times per frame).  The same rule
fill can be written directly into a builder.

## What Changes

- Replace `sectionLabel`'s string concatenation with a builder that writes
  the prefix, label, space and repeated `─` fill inside a single
  `ansiStyled`-equivalent wrapper for TrueColor/Ascii and keeps the
  fallback for quantised profiles.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
