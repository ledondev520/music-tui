# Proposal: lint-strwidth-demorogan

## Why

staticcheck QF1001 flags the negated conjunction in `strWidth`'s inline
3-byte UTF-8 guard.  Rewriting it with the equivalent positive-overlong
and surrogate checks keeps `golangci-lint` at zero issues.

## What Changes

- Replace the double-negated guard with explicit overlong/surrogate
  comparisons.

## Impact

- No behaviour change; lint gate clean (`skip_specs: true`).
