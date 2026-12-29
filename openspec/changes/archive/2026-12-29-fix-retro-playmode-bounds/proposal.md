## Why

会话恢复与设置读取路径直接从持久化值构造枚举而没有范围校验：

- `NewApp` 使用 `playMode(sess.PlayMode)` 原样还原播放模式；若存储值越界（手动编辑、旧版本或损坏），`playMode` 不属于四个已知模式，`nextTrackPos` 会落入 `default` 分支按顺序播放、状态栏图标返回 `"?"`，且按 `m` 循环后会以错误起点继续。
- `NewApp` 使用 `sess.RetroIdx` 原样还原 Lo-Fi 档位；越界值传给 `player.SetRetroPreset` 会被夹到 0，但 `a.retroIdx` 仍保留越界值，状态栏会显示异常 retro 标记且 `R`/`r` 行为起点错误。
- `loadSession` 对 `PlayMode`/`RetroIdx` 只做整数解析，不校验范围。

## What Changes

- `NewApp` 将还原的 `playMode` 夹到 `[0, playModeCount)`、`retroIdx` 夹到 `[0, audio.RetroPresetCount)`（非法值回退到默认）；与音量夹紧保持一致。
- 新增 `clampPlayMode` / `clampRetroIdx` 辅助函数（`model.go` 或 `actions_playback.go`）供 `NewApp` 使用。
- 新增测试：越界 `PlayMode`/`RetroIdx` 在 `NewApp` 中被夹回合法范围，状态栏图标与 retro 标签不会出现异常值；非法负数/超大值回退到 0。
- 更新 `settings-session` 规格「会话恢复」，补充非法播放模式与 Lo-Fi 档位的回退场景。

## Capabilities

- `settings-session`：会话恢复对越界的播放模式与 Lo-Fi 档位进行夹紧/回退，不出现未定义枚举状态。

## Impact

- 文件：`internal/tui/new_app.go`、`internal/tui/model.go`、`internal/tui/new_app_test.go`。
- 不受影响：合法值的恢复、持久化格式。
