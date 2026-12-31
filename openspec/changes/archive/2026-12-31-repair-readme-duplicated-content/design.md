## Context

第 496 轮为 README 命令行表补充 `--dry-run` 说明时，一次按行号定位的替换误把被截断的表格行尾（`--sort-by-field` … `--dry-run` 预览）写到了第一份文档末尾 `MIT，详见 [LICENSE](./LICENSE)。` 之后；随后一次追加式替换（匹配到了行尾旧文本）把整份 README 草案追加回文件尾部，形成 1490 行的双份内容。

## Decisions

- 以 `git show 13e4dcb:README.md` 为基准重建：保留第一份（1–746 行），修正许可行，丢弃 749 行之后的重复副本。
- 重新应用第 496–498 轮的命令行表说明（`--dry-run` / `--sync` / `--search` / `--list-tracks` / `--export-*` / `--history` / `--top-played` / `--export-backup` 行）与 `go generate ./...` 生成的键位表。
- 新增 `TestReadmeSingleDocumentStructure`（`internal/tui/keymap_consistency_test.go` 或同目录测试）验证：`# music-tui` 恰好一次、`## 功能特性 / Features` 恰好一次、`## 许可证 / License` 恰好一次、文件末尾行为完整许可行、不包含截断残留 `预览）le Tea`。

## 文档职责

`README.md` 为用户文档唯一入口；`CHANGELOG.md` 记录本次修复。
