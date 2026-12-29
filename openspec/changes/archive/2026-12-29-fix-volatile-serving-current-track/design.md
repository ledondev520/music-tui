## Context

`loadSession` 对缺失/非法 `KeyVolume` 返回 1.0；对 `"0"` 返回 0。`NewApp` 中 `if sess.Volume > 0 { vol = sess.Volume }` 把 0 当作缺失。`SessionState.Volume` 默认零值为 0，而 `NewApp` 在 `sess != nil` 时也可能收到测试里只填了 `LastTrackID` 的会话（`Volume == 0` 零值）——若直接把 0 视为静音，会改变既有测试与手工构造会话的语义。

## Goals / Non-Goals

- Goals：明确 `volume=0`（静音）在退出→重启后保留；缺失音量键仍默认 1.0。
- Non-Goals：不改变静音键 `M` 的语义；不持久化 `preMuteVolume`（重启后取消静音沿用默认 1.0）。

## Decisions

- 用哨兵：`loadSession` 在 `volume` 键缺失或非法时写入 `-1` 表示「未设置」，显式值（含 0）原样返回；`NewApp` 改为 `if sess.Volume >= 0 { vol = clampVolume(sess.Volume) } else { vol = 1.0 }`。手工构造的 `SessionState{}` 中 `Volume == 0` 会恢复为 0——检查现有测试：`seedLibraryTracks` 测试不经过 NewApp；`NewApp` 相关测试显式设置 Volume（1.5）或 nil 会话；`quality_test.go` 不调用 NewApp。为兼容其它手工会话（如 `NewAppWithoutPlayer` 已设 1.5），零值会话在 `NewApp` 中会静音——需要检查 `main_test.go` 的 `loadSession` 空库断言仍期望 1.0（由哨兵保证）。
- 备选：增加 `VolumeSet bool` 字段——需改 `SessionState` 公共结构并让调用方显式设置；哨兵对现有字段零改动，但语义较隐晦，已在注释与测试中说明。
- 备选二：仅在 `loadSession` 中把 0 改成极小正数——破坏静音显示与用户意图，否决。

## Risks / Trade-offs

- `SessionState` 手工构造零值 `Volume` 会被当作静音；包内与 `cmd` 测试已核对，无调用方依赖「零值=默认 1.0」。
