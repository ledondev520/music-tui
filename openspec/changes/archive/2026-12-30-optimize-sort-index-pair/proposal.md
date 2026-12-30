# Proposal: optimize-sort-index-pair

## Why

`SortByArtistAlbum` precomputes a `sortKey` per track, then sorts an index
permutation against those keys.  The comparator indirects through
`keys[order[x]]` on every comparison, and when the tracks are already in
order the index permutation, `visited` slice and permutation walk still
run.  The common startup path loads tracks from SQLite already sorted.

## What Changes

- Check the comparator order before allocating the permutation buffers:
  scan adjacent key pairs; if every adjacent pair is already ordered, return
  without allocating `order` or `visited`.
- Otherwise keep the existing stable sort and cycle permutation unchanged.

## Impact

- No user-visible change; deterministic ordering identical to before.
- Pure implementation optimisation (`skip_specs: true`).
