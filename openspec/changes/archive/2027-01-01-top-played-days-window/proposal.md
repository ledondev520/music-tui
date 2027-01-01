# Proposal: top-played-days-window

## Why

`--days <N>` currently limits `--history[-json]` and `--scrobble-export[-json]`
to a recent window, and the `6` most-played overlay gained the same day
window through `d`. The CLI `--top-played` / `--top-played-json` modes have
no way to express that window, so scripts cannot reproduce the overlay's
"most played lately" view.

## What Changes

- `--days <N>` is accepted with `--top-played` and `--top-played-json` as
  well: entries are restricted to those whose last play falls within the
  last N UTC days (today is day 1; entries without a last-played time are
  excluded while windowed), then the existing `--query`, `--sort-by-field`,
  `--limit` and `--export-out` M3U handling applies.
- New `store.FilterPlayStatDays(entries, now, days)` with the same
  boundary rule as `store.FilterRecentDays`.
- Help text, README `--days` and `--top-played` rows, tests, specs.

## Impact

- `internal/store/history.go`, `cmd/music-tui/cli_history.go`,
  `cmd/music-tui/cli_args.go`, `cmd/music-tui/main.go`, `README.md`, tests
  and specs.
