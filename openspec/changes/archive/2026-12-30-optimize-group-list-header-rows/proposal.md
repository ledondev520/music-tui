# Proposal: optimize-group-list-header-rows

## Why

`renderGroupList` builds its title with nested `ansiStyled`/concatenation
(`iconWithSpace(icon)+T("library_title")+" · "+viewLabel`), builds the
count annotation via a separate builder + `ansiStyled`, concatenates the
header and passes it through `clipToWidth`.  Each frame allocates the
title string, the count string and the combined header.

## What Changes

- Write the group-list header row (icon, library title, " · ", view
  label, count annotation) straight into one pre-sized builder for
  TrueColor and Ascii when the collapsed status fits, keeping the
  `clipToWidth` fallback when the row overflows or the profile is
  quantised.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
