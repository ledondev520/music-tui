# Proposal: optimize-statusbar-dynamic-labels

## Why

`renderStatusBar` still formats its queue-count chip with `fmt.Sprintf(T("queue_count"), len(a.ids))` every frame and builds the retro label via string concatenation `" " + retroLabel(a.retroIdx) + " "`.  The localized queue template is fixed, so the chip can be rendered via `splitCountTemplate` + `writeIntBytes` without `fmt`.

## What Changes

- Replace the queue-count `fmt.Sprintf` with the existing split-template helper when the localized template has a single `%d`, keeping the `fmt` fallback.
- Keep the status bar output byte-identical across profiles.

## Impact

- No user-visible change.
- Pure implementation optimisation (`skip_specs: true`).
