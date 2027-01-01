## Why

用户经常需要拿到当前选中曲目的文件路径（在文件管理器打开、粘贴到命令行脚本或编辑器）。目前只能打开 `i` 曲目信息浮层——它并不显示完整路径——或退出应用后查询数据库。ranger、nnn、yazi 等成熟终端文件管理器普遍用一个对象动作键把当前对象路径写入系统剪贴板；终端通用方案是 OSC 52 转义序列，无需任何外部剪贴板工具、在 SSH/容器内同样可用。新增 TUI 动作“复制路径”（`y`），作用于本地曲目列表、歌单曲目、分组视图以及队列/最近播放/最常播放/重复曲目/收听统计浮层中当前选中的曲目。

## What Changes

- `internal/tui/clipboard.go`（新增）：`osc52Sequence(text string) string` 生成 `ESC ] 52 ; c ; <base64(text)> BEL`；`App.clipboardOut io.Writer`（默认 `os.Stdout`，测试可替换）与 `(a *App) copyPathCmd(text string) tea.Cmd` 写出序列。
- `internal/tui/keymap.go`：新增 `actionCopyPath ActionID = "library.copy_path"`，绑定 `y`，作用域 `scopeTracklist`、`scopeGroup` 与五个曲目浮层（歌单列表的 `y` 仍是复制歌单，不受影响）。
- `internal/tui/keys.go`：`globalAction` 处理 `actionCopyPath`：目标取 `copyPathTarget()`（与 `likeTarget` 相同，回退到当前播放曲目）；无目标状态栏提示 `No track to copy`，否则写出 OSC 52 序列并在状态栏显示 `Copied path: <path>`（2 秒后清除）。
- `internal/tui/i18n.go`：新增中英文文案键 `hint_copy_path`、`action_copy_path`、`copied_path`、`no_track_to_copy`。
- 文档与测试：`go generate` 刷新 README 快捷键表与 golden help；README 功能表补充；CHANGELOG；`internal/tui/copy_path_test.go`。

## Impact

- Affected specs: keybinding-system
- Affected code: internal/tui/clipboard.go, internal/tui/keymap.go, internal/tui/keys.go, internal/tui/i18n.go, internal/tui/state.go (clipboardOut 字段)
