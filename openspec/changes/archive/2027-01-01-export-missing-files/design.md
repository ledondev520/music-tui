# 设计

## 决策

- `parseArgsFull`：`--export-out` 配对检查加入 `missingFilesSet || missingFilesJSONSet`；`--csv` / `--absolute` 的目标校验加入 `(missingFilesSet || missingFilesJSONSet) && exportOut != ""`。
- `main.go`：在 `cli.missingFiles` 文本输出前判断 `cli.exportOut != ""` 时调用 `runMissingFilesExport(st, cli.exportOut, cli.exportQuery, cli.sortBy, cli.historyLimit, cli.absoluteExport, cli.csvExport, cli.dryRun, os.Stdout, os.Stderr)`；`--missing-files-json` 同理（共用同一命令，读取曲库并 collectMissingFiles 后过滤/排序/截断）。
- 复用 `collectMissingFiles`、`filterTracksByQuery`、`sortTracksByField`、`applyLimit` 与 `writeTrackList`，输出格式与其它导出完全一致。

## 备选方案

- 新增 `--missing-files-m3u <路径>`：与 `--export-out` 的统一修饰符冗余，放弃。

## 文档职责

- 行为契约：`openspec/specs/cli-launcher/spec.md`。
- 用户文档：`README.md` `--export-out`、`--missing-files` 行。
- 变更记录：`CHANGELOG.md`。
