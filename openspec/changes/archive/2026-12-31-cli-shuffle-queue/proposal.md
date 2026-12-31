# Proposal: 队列随机重排命令行

## Why

队列顺序类一次性模式已有 `--queue-move`、`--queue-reverse`、`--sort-queue`，但缺少与 TUI `queue.shuffle` 及 `--shuffle-playlist` 对称的随机重排。补齐后脚本与密钥用户可对持久化队列做 Fisher-Yates 洗牌，并支持 `--dry-run`。

## What Changes

- 新增一次性模式 `--shuffle-queue`：按 TUI 相同 Fisher-Yates 语义重排持久化队列的全部条目（含缺失条目，顺序随机后原样写回），打印 `Shuffled N queued tracks` 并退出 0；空队列或仅 1 项为无操作但仍打印摘要。
- `--dry-run` 打印 `Would shuffle N queued tracks` 而不写库。
- 与所有其他一次性模式互斥（退出 2）。
- 帮助（Play queue 组）、README、测试、spec delta 更新。

## Impact

- `cmd/music-tui/main.go`（flag、cliArgs 字段、校验、dispatch、`runShuffleQueue`）
- `cmd/music-tui/main_test.go`（help 列表）
- 新增 `cmd/music-tui/main_shuffle_queue_test.go`
- `README.md`、`CHANGELOG.md`、`openspec/specs/cli-launcher/spec.md`
