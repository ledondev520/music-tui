# Proposal: optimize-clip-terminal-length-guard

## Why

`clipToTerminal` measures every frame line with `strWidth` to decide
whether it overflows `a.W`.  Terminal display width can never exceed the
UTF-8 byte length of a line (single-byte printable ASCII is the densest
case; ANSI escapes are zero width), so a line with `len(line) <= a.W`
cannot overflow and needs no measurement.  `joinHorizontalTop`'s
single-line path also re-measures `strWidth(b)` for padding even though
the padding is always zero (`widths[i]` was just set to `strWidth(b)`).

## What Changes

- Guard `strWidth` in `clipToTerminal`'s scan and clip loop with
  `len(line) > a.W`.
- Drop the redundant second `strWidth` call and the dead padding branch
  in `joinHorizontalTop`'s single-line path.

## Impact

- No user-visible change; byte-identical output.
- Pure implementation optimisation (`skip_specs: true`).
