## Context

`trackRightColW(innerW, leftFixW)` 返回 `max(trackRightColMinW, trackRightColMaxW)`，仅当 `innerW-leftFixW-4` 更小时收缩，而中间列随后被强制 `max(...,4)`；因此中间列 4 + 右侧列 `min(10, innerW-leftFixW-4)` 在 `innerW < leftFixW+4+10` 时超过 `innerW`。`lipgloss` 的 `style.Render` 对超宽内容会折行，于是右侧文本被折成两行。分组列表与歌单列表同理。

## Decisions

- 在 `renderSharedTrackList` 与 `renderAddTrackResults` 中，计算 `midAvail := max(innerW-leftFixW-rightColW, 4)` 后若 `midAvail+rightColW > innerW-leftFixW`，把 `rightColW` 收缩为 `max(innerW-leftFixW-midAvail, 0)`，并用 `truncate(rightText, rightColW)`（列宽 0 时返回空串）保证不超过列宽。
- 分组列表：现有逻辑 `rightColW = min(rightColW, innerW-leftFixW-4)` 之后，计算 `midAvail = max(innerW-leftFixW-rightColW, 4)`，若超出则进一步收缩 `rightColW = max(innerW-leftFixW-midAvail, 0)`；计数文本用 `truncate(countStr, rightColW)`。
- 歌单列表：抽一个 `plListColW(innerW, leftFixW int) (midAvail, rightColW int)` 共享函数，按 `rightColW = min(plListMaxColW, max(innerW-leftFixW-4, 0))`，再在超宽时进一步收缩；`renderPlaylistListLevel` 与 `tickMarquees` 共用它，保证跑马灯宽度与渲染一致；右侧计数用 `truncate(countStr, rightColW)`。
- `truncate(s, 0)` 现返回 `"…"`（maxW<=1 分支），对新收缩到 0 列的场景需要返回空串；调整 `truncate` 使 `maxW <= 0` 返回 `""`，`maxW == 1` 仍返回 `"…"`；更新/补充 `truncate_test.go`。检查 `truncate_test.go` 现有 `max 0` 用例期望 `"…"` 需改为 `""`，并确认没有其他调用依赖 `maxW<=0` 返回 `"…"`。

- `playlist-list.golden` 夹具显式设 `plListMaxColW = 2`（强制最小 4 列计数列）而计数文本为 `3 tracks`（8 列），旧实现把计数折成两行；修复后截断为 `3 t…` 单行。该 golden 快照按新行为更新（`go test -run TestGoldenRender -update-golden`），其余快照不变。
