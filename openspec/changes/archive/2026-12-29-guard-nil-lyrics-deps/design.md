## Context

`NewApp` 初始化 `netCancel: func() {}` 与 `provider: buildLyricsProvider()`。测试常手工构造 `&App{...}`，未设置这两个字段。

## Goals / Non-Goals

- Goals：nil `netCancel`/`provider` 安全 no-op，不影响正常路径。
- Non-Goals：不改变 Provider 接口或链构建逻辑。

## Decisions

- `cmdLoadLyrics` 内：`if a.netCancel != nil { a.netCancel() }`；设置新 cancel 前也保证 `ctx` 仍创建，但如果 `a.provider == nil` 直接 `return nil`（且不写 `a.netCancel`）。
- `playResultMsg`：`a.lyricsLoading = msg.track != nil && a.provider != nil`。
- 测试：构造最小 `&App{searchInput, mqRow, tracks}`，`Update(playResultMsg{track:&t})` 不 panic，`lyricsLoading == false`；并验证 provider 非 nil 时 loading 为 true。

## Risks / Trade-offs

- 低风险：仅 nil 保护。
