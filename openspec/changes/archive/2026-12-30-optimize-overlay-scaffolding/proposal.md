# Proposal: optimize-overlay-scaffolding

## Why

Every scrollable modal overlay rebuilds its frame scaffolding from scratch:
`renderScrollableOverlayLazy` allocates separate title, hint, visible-body,
hint-copy and combined `all` slices each frame, `footerHints` grows a fresh
`[]keyHint` slice, and `renderFooterChips` concatenates `"❮"+key+"❯"` /
`" "+label+"  "` before styling even in the colourless Ascii profile where
no styling is emitted.

## What Changes

- Build the overlay row list in one pre-sized slice, clipping each title,
  visible body and hint row in place and appending the scroll indicator to
  the last clipped hint row.
- Reuse a per-App scratch array in `footerHints` (like `shortHints`).
- Render footer chips through `writeStyled` parts in every profile so the
  Ascii path writes pieces without concatenation.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
