# Design

- After `keys` is built, scan `i = 1..n-1` checking
  `sortKeyCompare(&keys[i-1], &keys[i]) <= 0`; if all hold, return early.
  This is O(n) and avoids the `order` and `visited` allocations plus the
  O(n log n) sort for already-ordered input (the SQLite load path).
- The sort path is unchanged for unordered input.
