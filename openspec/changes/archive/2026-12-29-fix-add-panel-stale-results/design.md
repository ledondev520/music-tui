## Context

`addResults` 是 `selectTrackIndices(a.tracks, a.addInput.Value(), a.formatPref)` 的结果，仅在 `applyAddFilter` 中重建（打开面板、输入变化、切换日）。`scanDoneMsg` 只重建本地 `filteredIdxs` 与分组脏标记。

## Goals / Non-Goals

- Goals：`addResults` 始终是当前 `a.tracks` 的有效下标；越界访问安全。
- Non-Goals：不改添加面板交互语义；不在曲库扫描期间禁用面板。

## Decisions

- 在 `scanDoneMsg` 的 `if msg.tracks != nil` 分支末尾：`if a.addingTracks { a.applyAddFilter() }`（内部已做光标夹紧）。
- 渲染与动作读取结果下标前检查 `idx >= 0 && idx < len(a.tracks)`，越界直接跳过/返回 nil。
- 备选：仅在渲染时夹紧——动作处理仍会 panic，且错位问题仍有残留，否决。

## Risks / Trade-offs

- 低风险：仅在曲库重载且面板打开时多一次过滤计算（O(n)），用户显式操作触发。
