# Proposal: 命令行生成 Shell 补全脚本

## Why

`music-tui` 已拥有 60 多个命令行选项，但没有任何 shell 补全支持，用户只能记忆或查 `--help`。成熟 CLI（`kubectl completion`、`gh completion`、`docker completion`、`rustup completions`）均提供从程序自身选项清单生成的 `bash` / `zsh` / `fish` 补全脚本，避免补全与真实选项漂移。本项目的选项定义集中在 `parseArgsFull` 的 `flag.FlagSet`，可在运行时遍历得到完整旗标清单并生成补全。

## What Changes

- 新增 `--completion <shell>`：`shell` 取 `bash`、`zsh`、`fish`；输出对应 shell 的补全脚本到标准输出并退出 0。脚本由 `flag.FlagSet.VisitAll` 动态收集全部旗标生成（`bash` 的 `complete -W`、`zsh` 的 `#compdef` + `_arguments` 或 `compdef` 包装、`fish` 的 `complete -c music-tui -l <long>` 行），保证与 `--help` 选项集合同步。
- `--completion` 缺失或空值、shell 不在允许集合时以退出码 2 退出并输出可读错误；与其他一次性模式互斥（退出 2）；只读，不打开数据库、不启动 TUI。
- 帮助（General 组）与 README 更新。

## Capabilities

- `cli-launcher`: 新增 shell 补全脚本生成命令行要求。

## Impact

- 受影响代码：`cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`。

## Non-Goals

- 不补全位置参数（音乐目录）或 `--take-value` 的值（如 `--sort-by` 字段）。
- 不安装补全文件到系统目录（只打印到标准输出）。
