# Proposal: remove-unused-save-action

## Why

`actionSave` (`"overlay.save"`) is declared in `keymap.go` but has no registry
binding, no handler and no reference anywhere in code, tests, specs or docs.
It is dead surface that suggests a non-existent "save overlay" action in the
action-ID list.

## What Changes

- Remove the `actionSave` constant.

## Impact

- Capability: keybinding system (internal action list).
- No behaviour change: the action was unbound and unreachable (`skip_specs:
  true`).
