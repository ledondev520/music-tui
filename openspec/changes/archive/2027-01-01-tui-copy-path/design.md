## Context

键位注册表 `keyBindings` 是物理键与动作的唯一来源；`Validate()` 检查同一作用域内键冲突与 `forbiddenKeys`。`globalAction(action, msg)` 处理所有作用域共享的行为（如 `actionLike`、`actionTrackInfo`），`likeTarget()` 已统一解析浮层游标、分组首曲目与曲目列表上下文的当前选中曲目。TUI 运行于 Bubble Tea alt-screen；OSC 52 序列（`ESC ] 52 ; c ; base64 BEL`）不改变屏幕内容，终端据此写系统剪贴板，SSH/容器内也可用。

## Decisions

1. **OSC 52 而非外部工具**：不引入 `atotto/clipboard` 之类依赖，不依赖 xclip/xsel/wl-copy 是否安装。序列写入 `a.clipboardOut`（`io.Writer`，默认 `os.Stdout`，在 `NewApp` 初始化）以便测试捕获。
2. **键位与作用域**：`y` 在 `scopeTracklist`（覆盖本地曲目与歌单曲目）、`scopeGroup`（取分组首曲目）与队列/最近/最常播放/重复/收听统计浮层绑定 `actionCopyPath`；`scopePlaylistList` 的 `y` 已用于复制歌单，保持不变。
3. **目标解析**：新增 `copyPathTarget() *library.Track`：浮层优先取对应 `*CursorTrack`，分组视图取当前分组首曲目，曲目列表取 `ctx.LikeTarget(a)`，最终回退 `a.currentTrack`。路径为空时仍复制空串？→ 若 `strings.TrimSpace(path) == ""` 视为无目标并提示 `No track to copy`。
4. **反馈**：状态栏 `Copied path: <path>` / `已复制路径：<path>`，`statusMsgExpiry = now + statusMsgDuration`。写序列失败（writer 返回错误）时状态栏显示 `No track to copy`？→ 显示通用文案 `Could not copy path`（新键 `copy_path_error`）；`Copy` 失败场景少，但测试可覆盖。
5. **测试**：`copy_path_test.go`：OSC 52 序列格式（含 base64 解码回原文、控制字符不破坏）；在本地列表、歌单曲目、分组视图与队列/最近浮层分别触发 `y` 后 captured 输出包含序列且 statusMsg 为 `Copied path:`；无曲目时提示 `no_track_to_copy` 且不写序列；歌单列表 `y` 仍为 `actionPlaylistDuplicate`。
