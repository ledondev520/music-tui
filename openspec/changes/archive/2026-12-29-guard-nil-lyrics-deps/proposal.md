## Why

`App` 在测试或离屏构造时常缺少 `NewApp` 才会设置的字段：`netCancel`（默认 no-op）、`provider`（歌词 Provider 链）。`playResultMsg` 处理会调用 `cmdLoadLyrics`，后者直接执行 `a.netCancel()` 并在 Cmd 中调用 `p.Fetch`，nil 时会 panic。已实测 `&App{...}` 收到 `playResultMsg{track: ...}` 立即 nil pointer dereference。

## What Changes

- `cmdLoadLyrics`：`netCancel == nil` 视为无在途请求；`provider == nil` 时返回 nil Cmd 且不设置 loading（或在 Update 处处理）。
- `App.Update` 的 `playResultMsg`：将 `lyricsLoading` 设为仅在 provider 非 nil 时为 true，避免永远 loading。
- 新增测试覆盖已挂曲目时 `playResultMsg` 与 `cmdLoadLyrics` 在 nil provider/netCancel 下安全。
- 不改生产 `NewApp` 初始化行为。

## Impact

- 能力：`lyrics-providers` 契约不变；`skip_specs: true`。
- 文件：`internal/tui/actions_settings.go`、`update.go`、测试。
