# Proposal: optimize-playlist-row-sgr-buffer

## Why

`writeOpenFgHex` and `writeOpenFgBoldHex` parse the hex colour into
floats and emit the SGR prefix byte-by-byte through eight builder calls
per playlist row.  In `renderPlaylistListLevel` these run for every
visible row (favourite icon + count column).  The same stack-buffer
prefix approach used by `writeStyledOpen` avoids the float round-trip
and per-piece builder calls.

## What Changes

- Reimplement `writeOpenFgHex` and `writeOpenFgBoldHex` with
  `appendSGRColor` into a `[32]byte` buffer and a single `b.Write`.
- Equivalent quantisation: `hexPair` → float round-trip → uint8, exactly
  as `appendSGRColor` does.

## Impact

- No user-visible change; byte-identical output (`skip_specs: true`).
