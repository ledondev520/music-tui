# Tasks

## 1. CLI 层

- [x] 1.1 `cmd/music-tui/main.go`：`--sort-queue` 旗标、`cliArgs` 字段、`sortQueueSet`、配对校验与互斥分支（计入 `modeCount`）、帮助文本（Play queue 组）、分发与 `runSortQueue(st, field, stdout, stderr)`；实现缺失条目占位稳定排序并写回 `queue_ids`（空队列保持 `[]`）。
- [x] 1.2 `README.md`：命令行「播放队列」表补充 `--sort-queue`，`--sort-by` 行说明扩展。

## 2. 验证

- [x] 2.1 `cmd/music-tui/main_test.go`：`TestParseArgsSortQueue`（合法 / 缺 `--sort-by` / 非法字段 / 与 `--sort-playlist` 互斥 / 与其他模式互斥）、`TestRunSortQueue`（按标题排序、缺失条目留在原索引、已排序保持不变、单条与空队列）；`TestHelpIsGroupedAndComplete` 补充 `--sort-queue`。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
