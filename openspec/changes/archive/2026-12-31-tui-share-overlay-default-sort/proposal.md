# Proposal: 共享最近播放 / 最常播放默认排序比较器

## Why

上一轮为排序循环回到默认项新增了 `restoreRecentDefaultOrder` 与 `applyTopPlayedSort` 的默认分支，但文件末尾已有的 `applyRecentSortDefault` / `applyTopPlayedSortDefault`（关闭浮层时恢复默认）实现了几乎相同的排序逻辑，形成两份重复且容易漂移的比较器。另外新写的 `restoreRecentDefaultOrder` 未像 `applyRecentSortDefault` 那样把零值播放时间排到最后。

## What Changes

- 抽出 `compareRecentPlayedAt(tx, ty time.Time) int`（较新在前，零值最后，相等返回 0）与 `compareTopPlayedDefault(x, y store.PlayStatEntry) int`（播放次数降序，再次最近播放时间降序），供循环回到默认与关闭浮层恢复四条路径共用。
- `restoreRecentDefaultOrder` 在 `recentTimes` 长度不匹配时保持当前顺序的安全回退不变；长度匹配时使用共享比较器（零值时间排最后）。

## Capabilities

无行为变化（除零值时间在循环回到默认时现在排到最后，与关闭浮层一致）：`skip_specs: true`。

## Impact

- 仅 `internal/tui/recent_top_sort.go` 及其测试。

## Non-Goals

- 不改动其他字段比较器或事件流程。
