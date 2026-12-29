## Context

`loadSession(st *store.Store)` 只依赖 `store.Open` 打开的临时 SQLite 与 `settings` 表；`resolveMusicDir(arg)` 只依赖参数与 `os.UserHomeDir`，均可在测试进程内验证，无需启动 Bubble Tea 或因音频设备缺失失败。

## Goals / Non-Goals

- Goals：覆盖会话恢复解析的所有回退分支与目录默认值。
- Non-Goals：不测终端交互；不 mock AAudio。

## Decisions

- 用 `store.Open(filepath.Join(t.TempDir(), "test.db"))` 建立真实 schema，再 `SetSetting`/`SetSettings` 写入后调用 `loadSession`。
- `resolveMusicDir` 用 `t.Setenv("HOME", t.TempDir())` 隔离，空目录即无 `Music` 子目录。

## Risks / Trade-offs

- 低风险：只新增测试。
