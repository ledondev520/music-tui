## 决策

`library.track_info` 是只读查看动作，语义上作用于“当前选中对象”而非隐藏的平铺光标；与 `library.like` 在分组视图作用于选中分组一致，把 `i` 加入 `scopeGroup` 并复用 `infoTarget` 的分组分支返回分组第一首曲目。`a`、`e`、`E` 仍保持不解析。

## 备选方案

- 从 `playback-control` 规格删除分组视图场景并移除 `infoTarget` 分组分支：会让分组视图无法查看曲目信息，且 OpenSpec 拒绝通过 MODIFIED 删除已有场景。

## 取舍

开放只读的 `i`，同步更新键位规格、审计测试与生成文档。
