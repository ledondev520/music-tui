# 设计

## 决策

- **写入函数 `writeUniqueGroupFile(dir, name, data)`**：扩展名由调用方决定（M3U 或 CSV），先生成基础路径 `dir/<SanitizeFilename(name)><ext>`；若该路径已存在且读出的字节与新数据完全相同则返回该路径（跳过写入）；否则用 `uniqueExportPath`/`uniqueCLIExportPath` 找到未占用路径并写入。为避免重复编解码，分组导出先在内存里生成各文件内容（M3U 用 `library.WriteM3U` 到临时缓冲或通过 `formatM3U`；实现上新增 `library.FormatM3U(tracks)` 复用 `WriteM3U` 的编码），再逐一比较/写出。
- **队列过滤导出**：`actionQueueExport` 遍历 `queueViewLen()` 的显示位置，通过 `queueIDAt(pos)` 取真实队列 ID 再 `findTrackByID`；无过滤时 `qFiltered == nil`，与旧实现等价。
- **dry-run**：仍按分组数计数，不读取已有文件（避免提前创建目录）。

## 备选方案

- 在 `WriteM3U` 内做覆盖前比较：会影响单文件导出（那些路径期望覆盖），不采用。
- 删除旧的同内容副本：破坏性太强，不采用。

## 文档职责

- 行为契约：`openspec/specs/cli-launcher/spec.md`、`openspec/specs/keybinding-system/spec.md`、`openspec/specs/playback-queue/spec.md`。
- 用户文档：`README.md` 队列浮层导出说明与命令行导出条目。
- 变更记录：`CHANGELOG.md`。
