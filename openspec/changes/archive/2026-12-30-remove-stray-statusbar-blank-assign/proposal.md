# Proposal: remove-stray-statusbar-blank-assign

## Why

`renderStatusBar` still contains a leftover `_ = writeChip` statement
after the `writeChip` closure was wired into the row-writing code.  It
is dead code and misleads readers into thinking the closure is unused.

## What Changes

- Remove the stray `_ = writeChip` line.

## Impact

- No behaviour change; cleanup only (`skip_specs: true`).
