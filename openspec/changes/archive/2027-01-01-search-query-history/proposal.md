# Proposal: search-query-history

## Why

The shared `/` search input starts empty every time. Listeners repeat the
same queries often (`s:miles`, `a:"kind of blue"`, `f:flac`); mature tools
(fzf, ripgrep's shell history, VS Code find widget, k9s `/` filter) let the
user recall and cycle recent queries from the input. A per-session ring of
submitted queries is the smallest useful version and applies to every
search scope because they all share one input.

## What Changes

- New action `library.search_history_prev` bound to `Ctrl+P` (and
  `library.search_history_next` to `Ctrl+N`) in the search input scope.
  Pressing `Ctrl+P` while the input is open walks back through the queries
  submitted during this TUI session (most recent first) and fills the input;
  `Ctrl+N` walks forward and returns to the draft text that was being typed.
- Queries are recorded whenever a search play (Enter) commits the current
  text, trimmed, non-empty, de-duplicated (moving an existing entry to the
  front, cap 50).
- Works in every scope that uses the shared search input (library, playlist,
  queue, recent, most-played, duplicates, listening stats, add-tracks)
  because they all resolve actions from the same input scope.
- README key table regenerated, feature row updated, specs and tests.

## Impact

- `internal/tui/keymap.go`, `internal/tui/keys_search.go`,
  `internal/tui/state.go`, `internal/tui/i18n.go`, `README.md`, tests.
