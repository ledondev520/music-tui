# Proposal: optimize-key-resolve

## Why

Every key press runs `keyRegistry.Resolve`, which builds a fresh
`key.NewBinding(WithKeys(...), WithHelp(...))` — two allocations plus a
`[]string` copy per binding checked — just to test whether the key message
matches. `Binding` already stores the exact key strings (`Keys`) and
`tea.KeyMsg.String()` produces the canonical key string, so matching can
compare strings directly without constructing a binding.

## What Changes

- Add `bindingMatchesKey(bd Binding, keyStr string) bool` that checks whether
  `keyStr` equals or is a space-separated part of any entry in `bd.Keys`
  (matching `key.Matches` semantics for string keys) and use it in `Resolve`
  before any `Enabled` check side-effects? Order must stay: modal skip,
  Enabled, match.  Keep that order.
- Cache `tea.KeyMsg.String()` once per `Resolve` call instead of once per
  candidate binding (bubbles `key.Matches` calls `msg.String()` for each
  binding).
- Keep `keyBinding` only for help display callers.

## Impact

- Capability: keybinding system.
- Pure implementation optimisation (`skip_specs: true`); behaviour identical
  (keymap tests lock resolution).
