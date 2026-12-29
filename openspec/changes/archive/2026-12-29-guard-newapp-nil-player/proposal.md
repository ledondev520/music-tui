## Why

`NewApp` 与 `WithProgram` 直接调用 `player.SetVolume` / `player.SetRetroPreset` / `player.SetOnDone`，在无播放器（测试、离屏构造）时 panic；这也使 `NewApp` 这个启动入口长期无法被单测覆盖（0%）。代码其余路径已普遍对 nil player 守卫，启动路径是最后一处缺口。

## What Changes

- `NewApp` 在调用播放器设置音量/预设前判断 `player != nil`；`WithProgram` 在 `a.player == nil` 时直接返回。
- 新增测试：以 nil player 调用 `NewApp` 验证偏好恢复（语言/图标/格式/右侧面板/Tab）、会话音量/模式/预设、Favorites 初始化、临时目录创建、空曲库提示与 `Cleanup` 清理；`WithProgram(nil)` 不 panic。
- 不改 `NewApp` 签名与正常启动行为。

## Capabilities

- 无行为规格变化；`skip_specs: true`（仅健壮性守卫与测试）。

## Impact

- 文件：`internal/tui/new_app.go`、`internal/tui/app.go`、`internal/tui/new_app_test.go`。
