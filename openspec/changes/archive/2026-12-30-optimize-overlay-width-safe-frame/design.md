## Design

- `frameWidthSafe` 在 `renderUnclippedWidthSafe` 入口重置为 false，随后各
  overlay 渲染函数可能置 true（目前仅 `centerBoxDirect` 分支）。
- 非 overlay 的 `render()` 路径不改用它，沿用返回的 bool。
