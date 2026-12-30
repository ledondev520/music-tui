## Why

终端音乐播放器（如 ncmpcpp、termusic）通常通过 OSC 2 设置终端窗口/标签页标题，让用户在后台标签或窗口切换器中一眼看到当前播放曲目。music-tui 目前不更新终端标题，标签页只显示 shell 的名字。Bubble Tea 提供 `tea.SetWindowTitle` 命令，接入成本低且对不支持 OSC 2 的终端无副作用。

## What Changes

- 在 `App` 上缓存最近一次下发的窗口标题；曲目切换、停止、播放状态变化（暂停/继续）以及启动初始化时，若期望标题与缓存不同，返回 `tea.SetWindowTitle` 命令。
- 标题规则：无曲目时 `music-tui`；有曲目时 `▶ Title · Artist — music-tui`（播放中）或 `⏸ Title · Artist — music-tui`（暂停/停止/未初始化播放器）。
- 更新 `app-shell` 规格，新增「终端窗口标题」需求。
- 新增单元测试覆盖标题计算与命令去重。

## Capabilities

- `app-shell`：终端窗口标题随曲目与播放状态更新。

## Impact

- 文件：`internal/tui/app.go`、`internal/tui/update.go`、`internal/tui/keys.go`（媒体停止/退出路径）、`internal/tui/window_title_test.go`（新）、`openspec/specs/app-shell/spec.md`（经归档同步）。
- 不影响现有布局、渲染输出与 golden 快照（标题通过命令下发，不进入 `View()`）。
