# Design

- Add a direct scan-progress formatter (`scanning_progress` template has
  two `%d` placeholders: use `fmt.Sprintf` only if not simple; otherwise
  split around both `%d` and write `writeIntBytes` for done/total).
- Replace `fmt.Sprintf(T("scanning_progress"), ...)` on the loading path.
- Keep the hint-drop loop unchanged.
