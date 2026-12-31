# Design: 曲库同步 JSON 输出

## 决策

- 用 `--sync-json` 独立模式而非 `--sync --json` 修饰旗标，与 `--stats-json` / `--history-json` 风格一致；目录参数通过已有位置参数 `music-tui [music-dir]` 传入更简单：`--sync-json [music-dir]` 沿用 `resolveMusicDir(arg)` 或持久化目录。
- 抽取 `runSyncCore(st, dir, stdout, stderr) (added, updated, deleted int, firstErr error, code int)`，`runSync` 打印文本摘要；`runSyncJSON` 输出 JSON 对象（`error` 为 `*string`，无错误 `null`）。JSON 在致命错误时（目录无效）退出 1 并写 stderr。
- 输出格式 `{"added":..., "updated":..., "deleted":..., "error":...}` 字段名与 `--sync` 文本一致。

## 备选

- 在现有 `runSync` 文本后追加 JSON：混合输出对管道不友好，弃用。
