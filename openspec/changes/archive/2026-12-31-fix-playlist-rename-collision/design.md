# Design: 重命名唯一性校验

## 关键决策
- **校验放在 store 层**：`RenamePlaylist` 是所有入口（TUI、CLI）的公共路径，在此强制唯一/保留名/非空，避免任一入口遗漏。错误信息带 `rename playlist:` 前缀，CLI 原样包装输出。
- **保留名大小写不敏感**：与 `CreateUniquePlaylist` 对 `favorites` 的拒绝规则一致。
- **冲突判定按精确名称**：与 `uniquePlaylistName`、`GetPlaylistByName` 的精确匹配语义一致；仅排除自身 ID，因此改大小写（`Road` -> `ROAD`）仍允许。
- **空名称与仅空白**：拒绝并报错；CLI 在 parse 阶段已以退出码 2 拦截空白 `--rename-to`，store 层作为防御。
- **dry-run 保持同口径**：`runRenamePlaylist` 先做与真实执行相同的目标可用性校验再打印 `Would rename ...`；冲突时退出 1。
- **TUI 提示**：沿用 `playlistsLoadedMsg` 的错误路径（`playlist_load_error` + 错误文本），不改状态机结构。

## 备选方案
- 重命名时自动追加数字后缀：用户明确输入的目标名被悄悄改写，CLI 输出与预期不符，不采用。
- 仅在 CLI 层校验：TUI 仍可制造重名，不采用。

## 跨文档
- `openspec/specs/playlist-management/spec.md`、`openspec/specs/cli-launcher/spec.md` 通过 delta 更新；`README.md` 命令行表补重命名限制；`CHANGELOG.md` 记录修复。
