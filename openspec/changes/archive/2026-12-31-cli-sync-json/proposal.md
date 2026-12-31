# Proposal: 曲库同步 JSON 输出与 --sync 摘要

## Why

`--sync [dir]` 只打印一行人类可读摘要，脚本无法读取新增/更新/删除数量与首个错误。已有 `--stats-json` / `--history-json` 等结构化输出先例，补齐同步结果 JSON 输出。

## What Changes

- `runSync` 保持现有文本输出与退出码不变（总结行 + 非致命警告）。
- 新增 `--sync-json`（可配合 `--sync-dir <目录>` 或不带目录沿用已配置音乐目录）：执行同一次增量同步后向标准输出打印 JSON 对象 `{"added": N, "updated": N, "deleted": N, "error": "<首个非致命错误或 null>"}`，退出码与 `--sync` 一致（目录无效等致命错误退出 1 且不输出 JSON）。
- `--sync-json` 与 `--sync` 及所有其他一次性模式互斥，冲突退出 2；帮助 Library 组列出。

## Capabilities

- `cli-launcher`: 新增曲库同步 JSON 输出要求。

## Impact

- 受影响代码：`cmd/music-tui/main.go`（含帮助 Library 组）、`cmd/music-tui/main_test.go`、`README.md`。
- 复用现有 `runSync` 核心逻辑：抽取 `syncLibraryDir(st, dir, stdout, stderr) (added, updated, deleted int, firstErr error, code int)` 或由 `runSync` 返回统计。

## Non-Goals

- 不输出每个文件明细。
- 不改变同步语义与并发行为。
