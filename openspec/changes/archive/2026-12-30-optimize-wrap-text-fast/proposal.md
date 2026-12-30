# Proposal: optimize-wrap-text-fast

## Why

`wrapText` splits a value into lines of at most maxW display columns for
the track info overlay and other callers.  Its short-string benchmark
allocates even for strings that fit on one line (it always builds a
result slice), and long ASCII lines go through `strWidth`/slicing paths
that allocate intermediate substrings.

## What Changes

- Fast-path the common case where the whole string fits within `maxW`:
  return a single-element slice pointing at the original string when it
  contains no newline, avoiding intermediate builder work.
- Check `wrapText` implementation for avoidable allocations on ASCII
  text and pre-size the result slice.

## Impact

- No user-visible change; identical wrapped output.
- Pure implementation optimisation (`skip_specs: true`).
