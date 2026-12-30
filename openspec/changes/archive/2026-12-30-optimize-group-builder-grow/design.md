# Design

- In `renderGroupList`, add `sb.Grow(innerW*(maxRows+2) + 256)` after
  computing `maxRows` (cap `maxRows` by `end-start` rows).
- Ensure `renderPanelBorder` still receives identical content.
- Benchmark `BenchmarkRenderGroupList10K` before/after.
