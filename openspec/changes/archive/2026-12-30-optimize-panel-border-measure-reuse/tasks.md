## 1. Implementation

- [x] 1.1 Add stack-buffer variant of `measurePanelLines` and use it in `renderPanelBorder`.
- [x] 1.2 Rewrite `clipToTerminalHeight` with newline scanning.
- [x] 1.3 Retype border/divider caches to typed int-keyed maps with mutex.

## 2. Verification

- [x] 2.1 Add unit tests for `clipToTerminalHeight` edge cases and tall panel borders.
- [x] 2.2 Golden snapshots unchanged; full gate suite; benchmark comparison.
