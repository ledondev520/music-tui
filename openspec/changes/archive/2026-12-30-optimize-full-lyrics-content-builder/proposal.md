# Proposal: optimize-full-lyrics-content-builder

## Why

`renderFullLyrics` writes the two-line header into a builder, converts it
to a string, then creates a second builder to concatenate the header, a
newline and the lyrics body before passing the combined string to
`renderPanelBorder`.  The header builder and its string are pure copies of
the final content that is generated immediately below.

## What Changes

- Write the header directly into the content builder (`writeStyled` + `\n` +
  divider + `\n`), then append the rendered lyrics body, growing the builder
  once for header + content when the body is already a string.
- Keep the lyrics body computation order and outputs identical.

## Impact

- No user-visible change; byte-identical output; golden snapshots unchanged.
- Pure implementation optimisation (`skip_specs: true`).
