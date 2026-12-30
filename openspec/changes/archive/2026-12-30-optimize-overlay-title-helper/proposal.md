# Proposal: optimize-overlay-title-helper

## Why

`renderHelpOverlay` writes its title row inline with a builder, while the
other overlays call `writeOverlayTitleRow` — and `renderHelpOverlay` still
recomputes `iconWithSpace(iconHelp())` and `T("help_title")` through a
hand-rolled closure separate from `writeOverlayTitleRow`.  `renderInfoOverlay`
also has its own inline title builder.  Unifying them on the shared helper
reduces duplication and keeps one TrueColor/Ascii writer.

## What Changes

- Use `writeOverlayTitleRow(&b, iconWithSpace(iconHelp()), T("help_title"))`
  for the help overlay title and the same for the info overlay, removing the
  duplicate inline TrueColor/Ascii code paths.

## Impact

- No user-visible change; byte-identical output.
- Pure code-consistency plus micro-optimisation (`skip_specs: true`).
