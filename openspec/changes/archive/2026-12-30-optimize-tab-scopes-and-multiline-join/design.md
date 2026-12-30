# Design

- `App.scopesScratch [6]Scope`; `activeScopes` uses `out := a.scopesScratch[:0]`
  and returns it; callers (runAction, resolveAction, currentHintScope,
  handleKey) read it immediately and never retain it.
- Tab bar: build body with a tiny stack buffer `var bbuf [64]byte` when
  icon+sep+label fit (always true in practice; fall back to concatenation
  otherwise) or cache body strings keyed by `activeIconSet` + `ActiveLang()`
  in package-level vars guarded by a mutex.  Simplest: since icons and
  labels only change on language/icon-set switches, compute them into
  `bodyBuf` on the stack per call with `copy`.
- `joinHorizontalTop` multi-line: first pass computes per-block line count and
  widest width with IndexByte scanning; second pass writes each row by
  slicing the r-th line of every block again with IndexByte counters.  Widths
  for line padding are computed per line during the second pass (or stored in
  a flat stack array as in the multi-line join).
