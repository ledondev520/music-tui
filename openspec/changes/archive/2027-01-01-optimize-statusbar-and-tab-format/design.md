## Context

`splitCountTemplate` already exists in `render_tab_groups.go` for single-`%d` templates and `writeIntBytes` writes decimal digits into builders. `renderStatusBarQuantized` and a few `render_tab_groups.go` sites still call `fmt.Sprintf`.

## Decisions

- Add `formatCountTemplate(tmpl string, n int) (string, bool)` in `render_tab_groups.go` (next to `splitCountTemplate`): returns the filled string and true when `splitCountTemplate` succeeds, else "", false.
- `renderStatusBarQuantized` queue chip and `render_tab_groups.go` count width / `fitWidthLeft` fallback call it first and use `fmt.Sprintf` only when ok is false.
- Behaviour is byte-identical; tests compare with `fmt.Sprintf`.

## Risks

- Templates with two verbs or non-`%d` verbs must keep the fmt fallback; covered by tests.
