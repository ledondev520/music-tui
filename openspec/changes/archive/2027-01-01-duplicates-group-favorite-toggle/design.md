# 设计

## 决策

- `actionLike` 全局分支在重复报告浮层（`overlayDuplicates` 与搜索输入回退后的 `overlayDuplicatesSearch`）解析当前组 `duplicatesAt(a.dupCursor)`，收集组内仍在曲库中的成员 ID，调用与收听统计组行相同的整组收藏逻辑；抽出一个共享辅助函数 `toggleFavoriteGroup(ids []string, label string) tea.Cmd` 并让收听统计组行与重复组共用，消息均为 `favoritesGroupChangedMsg`。
- `likeTarget()` 在重复浮层不再返回最佳成员（改为 `infoTarget` 继续返回最佳成员供 `i` 使用）。
- 空组或成员全部已不在曲库时返回 nil 不改变状态。

## 备选方案

- 仅切换最佳成员的收藏保持现状、另加键位：与收听统计整组收藏交互不一致，且浮层键位已满，放弃。

## 文档职责

- 行为契约：`openspec/specs/playback-history/spec.md`。
- 用户文档：`README.md` 重复曲目行。
- 变更记录：`CHANGELOG.md`。
