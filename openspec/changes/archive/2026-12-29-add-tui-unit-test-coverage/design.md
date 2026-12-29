# Design

- 使用现有 `testApp(tracks...)` 构造 App；需要 store 时用 `store.Open(filepath.Join(t.TempDir(), ...))`。
- 不触碰 `audio.Player`（无设备环境会跳过/崩溃）；只测状态与返回消息。
