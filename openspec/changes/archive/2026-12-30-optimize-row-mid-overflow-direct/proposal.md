# Proposal: optimize-row-mid-overflow-direct

## Why

`writeRowMid` computes `album`, `artist` and `title` strings and measures
all three; when the combined width overflows `w` it rebuilds the same
text through `rowMidText(t)` and then calls `fitWidth`, which measures
again and (on the overflow path) truncates via `ansi.Truncate`.  The
intermediate `rowMidText` builder is redundant because the three pieces
are already in hand.

## What Changes

- On the overflow branch, build the combined string from the already
  fetched `album`/`artist`/`title` into a local builder and pass that to
  `fitWidth`, avoiding the second acquisition of the track's display
  strings (and their sanitisation passes).

## Impact

- No user-visible change; byte-identical output (`skip_specs: true`).
