# Design

- `renderSharedTrackList`: add `sb.Grow(innerW*innerH + 512)` (or bounded to
  `innerW*(innerH)`) so row writes do not reallocate; keep the existing header
  and empty-state paths.
- `localTrackListCtx` HeaderTitle: cache the rendered plain-library title
  string (when `drilldown == nil`) in an App field keyed by language so
  toggling language refreshes it; drilldown headers keep the dynamic path.
- Verify byte-identical render with goldens and equivalence tests.
