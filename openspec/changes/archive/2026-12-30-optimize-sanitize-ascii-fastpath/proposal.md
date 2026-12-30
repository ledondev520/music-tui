# Proposal: optimize-sanitize-ascii-fastpath

## Why

`SanitizeDisplayText` is called for every visible track's title, artist
and album on every rendered frame.  Its scan uses `for _, r := range s`
with `unicode.IsControl(r)` per rune, which decodes UTF-8 and does table
lookups; then `strings.TrimSpace` does a second full Unicode scan.  For
the common printable-ASCII case a single byte loop that checks control
bytes and ASCII whitespace at the edges is equivalent and avoids both
Unicode passes.

## What Changes

- Add an ASCII fast path at the top of `SanitizeDisplayText`: when every
  byte is `< 0x80` and none is a control byte, return the ASCII-trimmed
  slice directly.
- Anything with control bytes or non-ASCII runes keeps the existing
  Unicode path unchanged.

## Impact

- No user-visible change; identical results (`skip_specs: true`).
