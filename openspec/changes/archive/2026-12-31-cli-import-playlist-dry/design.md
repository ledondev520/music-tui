# Design: 清理操作试运行扩展到歌单与队列变更

## 关键决策

- **计数逻辑复用真实执行路径的预计算**：在对应 `run*` 函数开头计算待变更集合（如 `queueRemoveMatches`、`missingQueueIDs`、歌曲路径匹配结果），dry-run 时打印集合大小后返回，真实路径继续使用同一集合，保证计数与结果一致。
- **歌单增删计数**：`--playlist-add` / `--playlist-remove` 只统计实际存在于曲库、且对歌单产生变化的路径（已在歌单的不重复添加，移除不存在的路径不计）。查看现有 `runPlaylistAdd` / `runPlaylistRemove` 逻辑后按同一规则计算。
- **校验顺序**：参数校验（空白名称、互斥、`--dry-run` 搭配检查）仍在解析阶段完成；运行期校验（歌单不存在、音乐目录读写失败）在 dry-run 路径同样执行并返回对应退出码，避免试运行对无效目标误报成功。
- **`--dry-run` 搭配检查扩展**：在解析阶段新增 `deletePlaylistSet`、`queueRemoveSet`、`queuePruneSet`、`playlistAddSet`、`playlistRemoveSet` 加入允许集合。

## 备选方案

- 只提供统一的 `--plan` JSON 输出：超出当前 CLI 文本风格，放弃。
