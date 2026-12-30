# Design

- bubbles `key.Matches(msg, kb)` iterates `kb.Keys()` and calls `msg.String()`
  for each; it matches when the key string equals one of the binding's keys.
  Some keys list aliases in one string (e.g. "pgdown", "space", ";") — the
  keys in `keyBindings` are single names per entry (check: `[]string{"esc"}`,
  `[]string{"ctrl+c"}`; some may contain "up"/"k" as separate slice items).
  Implement: split? Actually bubbles `key.Matches` uses `kb.Keys()` entries
  directly compared with `msg.String()`. If any declared key contains a space,
  bubbles compares literal including space (from key.WithKeys docs, each
  string is one key name).  So equality comparison per entry.
  Also handle `key.Help()`? not needed for matching.
- `msg.String()` allocates a string via KeyMsg.String(); calling once per
  Resolve halves the cost.  Use `ks := msg.String()`.
