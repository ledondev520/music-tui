# Design

- `renderHelpOverlay`: replace the inline `func() string { if fast { ... } }()`
  title with `writeOverlayTitleRow(&b, iconWithSpace(iconHelp()),
  T("help_title"))` and `ansiStyled` fallback, matching the info/dialog
  overlays.
- `renderInfoOverlay`: same replacement for its inline title builder.
