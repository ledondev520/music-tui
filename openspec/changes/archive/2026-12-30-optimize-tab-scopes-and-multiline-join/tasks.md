## 1. Implementation

- [x] 1.1 Reuse App scratch slice for `activeScopes`.
- [x] 1.2 Avoid per-tab concatenation in `renderTabBar`.
- [x] 1.3 Rewrite multi-line `joinHorizontalTop` without line slices.

## 2. Verification

- [x] 2.1 Existing keymap, tab and join equivalence tests plus goldens pass unchanged.
- [x] 2.2 Full gate suite; benchmark comparison.
