# Proposal: optimize-settings-active-row

## Why

`settingsRowLine` paints the active settings row by calling `ansiStyled`
on the whole line (allocating the styled string) and then allocating a
second styled padding string with `strings.Repeat`, concatenating them.
For TrueColor lines that fit, the SGR prefix, line, padding and reset can
be written straight into one builder.

## What Changes

- Build the active settings row directly in `settingsRowLine` for TrueColor
  when the line fits, writing the style prefix, line text, padding spaces
  and reset into one builder instead of two `ansiStyled` calls.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
