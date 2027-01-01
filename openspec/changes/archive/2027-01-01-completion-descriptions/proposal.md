# Proposal: completion-descriptions

## Why

`--completion bash|zsh|fish` currently emits bare flag names. Mature CLIs
(kubectl, gh, cargo, ripgrep) ship completions with one-line descriptions
per flag — zsh `_describe 'flag:description'`, fish `-l flag -d 'description'`,
bash `compgen` cannot show descriptions so it stays a word list. The flag
usage strings already exist in the `flag.FlagSet`; the completion generator
should reuse them as the single source of truth.

## What Changes

- The `--completion` handler passes flag name → usage pairs (from
  `fs.VisitAll`) instead of just names. `completionScript` renders:
  - bash: unchanged word list (descriptions are not supported by compgen).
  - zsh: `opts=('--name:description' ...)` with `:` escaped as `\:` and
    single quotes escaped; descriptions have newlines/tabs collapsed and
    trailing periods stripped? No — keep usage verbatim except collapsing
    whitespace.
  - fish: `complete -c music-tui -l name -d 'description'` with single
    quotes escaped as `\'` and backslashes doubled.
- Help/README unchanged; tests cover all three shells and escaping.

## Impact

- `cmd/music-tui/cli_args.go` (`completionScript` signature + call site),
  `cmd/music-tui/main_test.go`, specs.
