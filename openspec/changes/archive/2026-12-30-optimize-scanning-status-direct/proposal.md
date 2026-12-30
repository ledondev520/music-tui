# Proposal: optimize-scanning-status-direct

## Why

While the library is scanning, `renderStatusBar` formats
"  spinner  text" and wraps it with `ansiStyled`, which builds an
intermediate string via concatenation and then re-walks it to emit the
SGR prefix/suffix on TrueColor.  The text is fixed and small, so writing
the styled row straight into a builder is cheap and consistent with the
other status-bar direct paths.

## What Changes

- Write the loading status row directly for TrueColor/Ascii:
  put the formatted text into a stack-friendly builder, then emit the
  prefix and body; quantised profiles keep `ansiStyled`.

## Impact

- No user-visible change; byte-identical output (`skip_specs: true`).
