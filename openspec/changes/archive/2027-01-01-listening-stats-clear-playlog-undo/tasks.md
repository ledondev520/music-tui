# Tasks

- [x] 1.1 store: `RestorePlayLog` 实现与测试（保留时间戳、顺序、空行、零时间戳、不影响其他表）
- [x] 2.1 TUI: `undoPlayLog` 状态、`cmdClearPlayLog`/`cmdRestorePlayLog`、`listen` 动作处理器 `C`/`u`
- [x] 2.2 TUI: 键位注册表绑定 `listening_stats.clear_playlog`（`C`）与 `listening_stats.undo_clear`（`u`），i18n 文案，README 重新生成
- [x] 3.1 TUI 测试：清空、撤销恢复、过期、空日志无操作、搜索输入态 `C` 不触发、过滤/时间窗口下重算
- [x] 3.2 规格/README/CHANGELOG 更新，全量门禁与 openspec validate --all --strict
