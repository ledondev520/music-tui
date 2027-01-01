# Design: completion-flag-values

- `var completionValueFlags = map[string][]string{...}` in completion-descriptions.go
  (same cli_args.go) with sorted, deduplicated candidates:
  - "completion": {"bash", "fish", "zsh"}
  - "sort-by": {"added", "album", "artist_album", "duration", "format", "id",
    "key", "name", "offset", "path", "tracks", "title", "value", "year"}
  - "sort-by-field": {"album", "artist", "duration", "format", "title", "year"}
- bash: keep the flag word list for words starting with `-`; when the
  previous word is an enumerable flag and the current word does not start
  with `-`, emit a `case "$prev"` branch with `compgen -W "<candidates>"
  -- "$cur"`.
- zsh: after `_describe 'option' opts` add:
  `case "$words[CURRENT-1]" in --completion) _values 'shell' bash fish zsh;; ... esac`
  — simpler: `case "$words[CURRENT-1]" in <flag>) compadd -- <cands>;; esac`.
- fish: for each enumerable flag present in the sorted flag list emit an
  extra line `complete -c music-tui -l <name> -r -a '<cands>'` right after
  its definition line.
- Tests assert exact fragments for all three shells and that every key in
  completionValueFlags exists among the help flags.
