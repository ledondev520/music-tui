# Proposal: 设置项命令行读写

## Why

部分设置（曲库排序、在线歌词开关等）只能在 TUI 设置面板里修改；脚本初始化环境或查看当前配置值时没有入口，只能手工操作数据库。

## What Changes

- 新增 `--get-setting <键>`：读取并打印单个设置值（不存在时打印空行并以 0 退出）。
- 新增 `--set-setting <键>=<值>`（可重复）：一次写入一个或多个设置（同键后者覆盖前者），打印 `Set <N> settings`。
- 两模式互斥并与其他一次性模式互斥；空键、缺少 `=` 的参数退出 2。

## Capabilities

- `cli-launcher`: 新增设置项命令行模式。

## Impact

- 受影响代码：`cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`。
- 复用 `Store.GetSetting` / `Store.SetSettings`。

## Non-Goals

- 不校验键名白名单（与 `settings` 表保持透传，未知键也可写入）。
- 不提供删除单个设置的命令行。
