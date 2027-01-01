# Proposal: playlist-merge-search

## Why

`--merge-playlist <src> --into-playlist <dst>` copies every track of the
source playlist into the destination (creating it when missing), while
`--playlist-add-search` appends **library** matches.  Users cannot copy only
a filtered slice of one playlist (e.g. one artist from a big mix) into
another playlist, or merge the result of a playlist comparison.

## What Changes

- Extend `--merge-playlist` / `--into-playlist` with the `--query`, `--sort-by`
  and `--limit` modifiers: the source playlist's tracks are filtered, sorted
  and limited before merging.  `--dry-run` previews the filtered count; the
  existing `Merged N tracks into <dst>` / `Would merge N tracks into <dst>`
  output is unchanged; auto-creation of a missing destination uses the same
  filtered subset.
- `--query` (with `--merge-playlist`) is added to the `--sort-by`, `--limit`,
  `--dry-run` allow lists and the `--query` validation;
  `--merge-playlist` keeps its dedicated `--into-playlist` pairing rules.
- README command-line table row and CHANGELOG updated; new tests cover
  filtered merge, sort/limit, dry-run, auto-created destination and invalid
  combinations.
