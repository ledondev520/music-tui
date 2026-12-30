# Proposal: optimize-fitwidthleft-row-overflow

## Why

`writeFitWidthLeftRow` formats `pre + n + suf` with `fmt.Sprintf` when the
count column overflows the narrow `rightColW`, then hands the string to
`fitWidthLeft`, which truncates it.  On very narrow terminals the count
column overflows on every group row, so the per-row `fmt.Sprintf` shows
up in profiles.  Building the overflow string in a small stack buffer
with `writeIntBytes` avoids `fmt` entirely.

## What Changes

- On the overflow branch, build `pre + decimal(n) + suf` in a local
  builder (or stack `[64]byte` when small) and pass it to `fitWidthLeft`.

## Impact

- No user-visible change; byte-identical output (`skip_specs: true`).
