# Design

- Replace `keep := make([]bool, len(tracks))`; `best` is already a map keyed
  by dedup key.  Iterate `idxs` in order and track the winner position per
  key; for output order, a second pass over `idxs` is needed only if we don't
  know the winners.  Current implementation builds `keep` then filters in
  input order.
- Store winners in a small `map[int]struct{}` of positions (`len(best)`), or
  better, reuse a scratch `winnerStamp []uint32` on the receiver?  This is a
  package-level helper without App state; the bool slice is 10KB (one alloc).
  The bigger cost is 10k key strings from `formatDedupKey` converting the
  stack buffer to string — can avoid via map key struct?  Map key must be
  comparable; key is string.  Could intern keys in a map[string]... which
  still allocates on miss.  Instead compare keys via a reusable `map[string]int`
  is unavoidable for string keys unless using a hash map with []byte lookup
  (`map[string]int` lookup with string(buf) is zero-alloc for lookup but map
  insertion copies string).  Option: build `keys []string` once? no.
- Simple win: keep slice -> replace with `keep := make([]bool, len(tracks))`
  reused via `sync.Pool` or package-level with size?  Actually bool slice of
  len(tracks) is 1 alloc, cheap; the 10k allocs come from formatDedupKey's
  `string(buf)`.  Use unsafe-free approach: a custom open-addressed table
  keyed by hashes with string comparison against track fields?  Too complex.
- Alternative: for entries whose key appears once (no duplicate artist/album/
  title), they are always kept.  Build map[string]struct{} of duplicates only:
  first pass count keys via map[string]int still allocates keys. Hmm.
- Use `map[string]int` (existing) but avoid `keep` bool slice by storing
  winner pos->quality then sorting winners by position: iterate best map into
  positions slice and `slices.Sort` — O(k log k), k=len(best) winners.  Saves
  the len(tracks) bool alloc (1 alloc). Marginal; docs should reflect
  measured change.

## Scope adjustment

After prototyping, the bool-slice removal yields ~1 alloc saving; the key
string allocations dominate.  Keep the change focused on removing the
full-library bool slice by sorting winner positions (stable order preserved
by sorting positions ascending), verified by equivalence test.
