# Proposal: optimize-strwidth-utf8-decode

## Why

CPU profiles of frame rendering put ~16% of samples in
`unicode/utf8.DecodeRuneInString`'s slow path, called from `strWidth`'s
non-ASCII branch.  The function only needs the rune value and its byte
length for the common 2-byte (Latin-1, Greek, Cyrillic) and 3-byte
(punctuation, arrows, box drawing, symbols — the UI's own glyphs) UTF-8
forms; decoding those inline avoids the helper call per rune.

## What Changes

- Decode valid 2-byte and 3-byte UTF-8 sequences inline in `strWidth`
  before falling back to `utf8.DecodeRuneInString`.
- Invalid, overlong, surrogate or 4-byte sequences keep the existing
  fallback, so results stay identical to `ansi.StringWidth`.

## Impact

- No user-visible change; byte-identical output.
- Pure implementation optimisation (`skip_specs: true`).
