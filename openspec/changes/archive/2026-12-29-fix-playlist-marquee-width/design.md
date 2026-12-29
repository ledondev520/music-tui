## Context

`renderPlaylistListLevel` 计算 `rightColW := a.plListMaxColW`（`< 4` 时取 4），中间列宽 `innerW - leftFixW - rightColW`。`tickMarquees` 用常量 `plRightColW = 8` 计算 `plMidAvail`。跑马灯 `Marquee.Tick(width)` 仅在 `textW <= width` 时不滚动，`Render(width)` 也以 `textW <= width` 决定是否滚动——两者传入 width 不一致会造成渲染判定与滚动步进不匹配。

## Decisions

- 在 `tickMarquees` 中提取与渲染一致的计算：`rightColW := a.plListMaxColW; if rightColW < 4 { rightColW = 4 }`，然后 `plMidAvail := listW - leftFixW - rightColW`。
- 不改变 `refreshPlListMaxColW` 的最小值 4 与渲染逻辑。

## Risks / Trade-offs

- 未调用 `refreshPlListMaxColW` 的手工构造测试状态 `plListMaxColW` 为 0，会走 `< 4` 回退到 4，与之前 8 不同；现有测试不依赖 8（需运行全套验证）。
