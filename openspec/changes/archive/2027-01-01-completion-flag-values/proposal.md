# Proposal: completion-flag-values

## Why

The zsh and fish completions now describe flags, but value-bearing flags
such as `--completion`, `--sort-by`, `--sort-by-field`, `--completion`'s
shells, `--listening-stats-days` (integers) and `--set-setting` keys have
no value hints: pressing tab after `--completion ` or `--sort-by ` offers
nothing. Mature CLIs (cobra, clap) attach value candidates to options.

## What Changes

- `completionScript` gains static value candidates for enumerable flags:
  - `--completion`: bash zsh fish
  - `--sort-by`: title album artist_album year duration format added (plus
    `key value path offset id name tracks duration added` context modes?
    Keep to the common sort fields listed in the flag usage: title, album,
    year, duration, format, added, artist_album; plus key, value, path,
    offset, id, name, tracks)
  - `--sort-by-field`: title artist album format year duration
  - `--playlist-diff`-only flags: none.
- zsh: `_arguments` is overkill; keep `_describe` for options and add a
  simple `case "$words[CURRENT-1]"` completion using `compadd` for the
  candidate lists (options first when the current word starts with `-`).
- fish: emit `complete -c music-tui -l name -r -a 'cand1 cand2'` after the
  flag definition line (or combined) for each enumerable flag.
- bash: keep word list (add candidate words after the flags in the compgen
  word list? no — switch to a `case "$prev"` block returning candidates).

## Impact

- `cmd/music-tui/cli_args.go`, `cmd/music-tui/main_test.go`, README
  `--completion` row, specs.
