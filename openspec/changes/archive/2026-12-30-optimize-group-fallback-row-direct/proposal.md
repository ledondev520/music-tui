# Proposal: optimize-group-fallback-row-direct

## Why

In `renderGroupList`'s non-fitting fallback branch (long titles or
unexpected count templates), every row concatenates `iconCol + mid +
countBuf.String()` into a string and then calls `writeStyledText`, which
allocates an intermediate builder for the styled segment.  The fallback
is rare for normal data but hits long CJK titles and legacy templates,
and the row body can be written directly into the panel builder like the
fitting fast path already does.

## What Changes

- Write `iconCol`, the fitted middle column and the count column directly
  into `sb` via `writeStyledText`-equivalent profile-aware segment
  emission instead of building `line` first:
  - TrueColor: `writeStyledOpen` + segments + reset.
  - Ascii: plain segments.
  - Other profiles: keep the legacy `ansiStyled` path.
- Avoid `mid += " · " + sub` allocation when `sub` is empty (already
  guarded) and when `mid` fits `midAvail` (reuse title/sub segments).

## Impact

- No user-visible change; byte-identical output (`skip_specs: true`).
