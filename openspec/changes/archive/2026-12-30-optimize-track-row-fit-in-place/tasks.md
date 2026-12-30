## 1. Implementation

- [x] 1.1 Add in-place middle and right cell writers with full-width fast paths.
- [x] 1.2 Use them in the shared track-list row loop for the non-decorated branches.
- [x] 1.3 Use them in the add-tracks results list.

## 2. Verification

- [x] 2.1 Add equivalence tests comparing in-place output with fitWidth/rowMidText for fitting, exact and overlong rows.
- [x] 2.2 Golden snapshots unchanged; full gate suite; benchmark comparison.
