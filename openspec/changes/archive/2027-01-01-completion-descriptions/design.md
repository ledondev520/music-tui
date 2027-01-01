# Design: completion-descriptions

- `completionScript(shell string, flags []completionFlag) (string, error)` with
  `type completionFlag struct { Name, Usage string }`. Call site builds the
  slice from `fs.VisitAll` (sorted by name inside `completionScript`).
- `completionDesc(usage string) string`: `strings.Join(strings.Fields(usage), " ")`.
- zsh: value `'--name:desc'` with `\` → `\\`, `'` → `'\''`, `:` → `\:`.
- fish: `complete -c music-tui -l name -d 'desc'` with `\` → `\\`, `'` → `\'`.
- bash: unchanged output shape (`--name` words only).
- Empty usage renders `--name` with no colon part and fish without `-d`.
