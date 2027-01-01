# Design: search-query-history

- State in SearchState or App: `searchHistory []string` (newest first),
  `searchHistIdx int` (-1 = editing draft; 0 = newest), `searchHistDraft string`.
- `recordSearchHistory(q string)`: trim; ignore empty; if q equals
  history[idx] remove it; prepend q; cap at `searchHistoryLimit = 50`;
  reset searchHistIdx = -1, searchHistDraft = "".
- `searchHistoryPrev()`: if idx == -1, save current input value as draft.
  If len == 0 return. idx++ bounded to len-1; set input to history[idx];
  re-apply the active scope filter via a small `reevalSearchInput()` that
  mirrors forwardToInput's per-scope apply calls (library applyFilter,
  playlist, queue, recent, top-played, duplicates, listening stats).
- `searchHistoryNext()`: if idx <= 0 → idx = -1, restore draft; else idx--,
  set input to history[idx].
- Opening the search clears idx/draft (input draft not persisted).
- Scope: both bindings in `scopeInputSearch` only (not add-tracks).
  i18n `action_search_history_prev` / `action_search_history_next`
  ("Previous search" / "Next search", ZH "上一条搜索" / "下一条搜索"),
  labels `hint_search_history`? use existing `action_top`/`action_bottom`
  labels? Provide dedicated keys `action_search_history_prev` etc.
- forwardToInput: bubbles textinput may consume ctrl+p/ctrl+n? bubbletea
  keymap dispatches Ctrl+P as a KeyMsg string "ctrl+p"; our registry
  resolves it first in runAction before forwarding, so binding wins.
  Tests must confirm typing text still works.
