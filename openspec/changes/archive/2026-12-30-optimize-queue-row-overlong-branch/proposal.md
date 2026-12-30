# Proposal: optimize-queue-row-overlong-branch

## Why

In `renderQueueOverlay`'s `rowAt`, the profile lookup and the
TrueColor/Ascii fast-path construction happen even for overlong rows that
take the fallback branch, and the overlong branch builds a raw string via
`writeRow` then calls `padRight` before `ansiStyled`.  Fitting rows on
the common path can skip the unnecessary raw builder setup by checking
`rowW > innerW` before resolving the profile.

## What Changes

- Move the `rowW > innerW` early return before the profile lookup so
  overlong rows are handled first and the common path resolves the
  profile once per call. (Minor restructuring; same bytes.)

## Impact

- No user-visible change (`skip_specs: true`).
