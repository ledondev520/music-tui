# Proposal: optimize-truncate-no-builder

## Why

`truncate`'s printable-ASCII fast path builds the truncated string with a
`strings.Builder`, `Grow`, `WriteString(s[:maxW-1])`, `WriteString("…")`
— three method calls to concatenate two pieces where a single allocation
`string` concatenation suffices (Go's compiler builds `s[:maxW-1] + "…"`
in one allocation).  `truncate` runs on every overflowing row/line.

## What Changes

- Replace the builder in `truncate`'s ASCII fast path with a direct
  concatenation `s[:maxW-1] + "…"`.

## Impact

- No user-visible change; byte-identical output.
- Pure implementation optimisation (`skip_specs: true`).
