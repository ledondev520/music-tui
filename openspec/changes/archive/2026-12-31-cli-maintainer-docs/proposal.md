# Proposal: 更新命令行实现与文档维护约定

## Why

最近约 20 轮持续为 `cmd/music-tui/main.go` 增加一次性命令行模式（现已超过 3600 行、60 多个旗标），但维护约定没有同步更新：

- `ARCHITECTURE.md` 的分层图与「扩展检查清单」只覆盖 TUI/音频/存储，未说明单文件命令行的既有结构（`cliArgs`、`modeCount` 互斥、帮助分组、`run*` 函数约定、JSON 输出字段习惯、`--dry-run` 修饰旗标），新维护者或 agent 容易绕开这些约定。
- `CONTRIBUTING.md` 的门禁命令未提示新增 CLI 旗标时需要同步的测试（`TestHelpIsGroupedAndComplete` 的旗标清单）与 OpenSpec spec delta 要求。
- `README.md` 的歌单与收藏功能行已把几十个 CLI 旗标塞进一句，可读性差，查找某个命令需要从头扫到尾。

目标：把维护约定写进单一来源（`ARCHITECTURE.md` 与 `CONTRIBUTING.md`），并把 README 里冗长的命令行旗标清单抽为独立的「命令行 / Command Line」小节，按主题分表，功能表只保留入口说明与链接。

## What Changes

- `ARCHITECTURE.md`：
  - 分层图补充 `cmd/music-tui` 只依赖 `store` / `library` / `lyrics` / `tui` 的事实说明（已有图中 cmd 位于顶部，补充命令行一次性模式不进入 TUI 状态、不初始化音频）。
  - 「扩展检查清单」新增「新增 CLI 一次性模式」条目：注册旗标与 `cliArgs` 字段；按实际模式计入 `modeCount`（修饰旗标如 `--export-out`、`--sort-by-field`、`--dry-run` 不计入）；互斥分支给出明确错误；帮助文本归入既有六个分组之一并更新 `TestHelpIsGroupedAndComplete`；`--xxx-json` 与文本变体共享查询顺序；破坏性操作支持 `--dry-run`；同步 `openspec/specs/cli-launcher/spec.md`（通过 change 归档）与 README 命令行表。
  - 「持久化」补充说明一次性 CLI 模式只通过 `store.Store` 读写，不直接 SQL。
- `CONTRIBUTING.md`：在门禁或贡献流程中加入「新增或修改 CLI 旗标」检查项：更新帮助分组测试与 README 命令行表，并在 `openspec/changes/<name>/specs/cli-launcher/spec.md` 写明行为契约。
- `README.md`：新增「命令行 / Command Line」小节（放在「快捷键」之后、「数据存储」之前），按主题（曲库与检索、歌单、播放队列、历史与统计、设置与数据、格式与通用规则）用表格列出全部一次性选项与输出摘要约定；「歌单与收藏」功能行中冗长的旗标清单收束为「完整命令行选项见[命令行](#命令行--command-line)」并保留少数最常用示例。保持所有现有锚点与被 README 生成块或测试检查的内容不变。

## Capabilities

无行为变化：`skip_specs: true`。

## Impact

- 文档：`ARCHITECTURE.md`、`CONTRIBUTING.md`、`README.md`。
- 不改动 Go 代码与测试断言。

## Non-Goals

- 不重构 `cmd/music-tui/main.go` 的代码结构（仅文档同步）。
- 不逐条重复 `--help` 的完整描述，表格只给一句话摘要并指向 `--help`。
