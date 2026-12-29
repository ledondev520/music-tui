## Why

`tui.NewApp`（约 270 行）既负责从设置表恢复 UI 偏好，又负责构造 textinput/marquee/progress 子模型、创建临时目录、构建歌词 Provider、排序曲目并预置当前曲目。它是包内唯一未被任何测试覆盖的关键启动路径（`NewApp` 不可测的原因之一是它直接调用 `audio.NewPlayer` / 全局 `speaker`），且逻辑混杂使 `st == nil`、空曲库、会话恢复等分支难以单独验证。

## What Changes

- 将 `NewApp` 中「从 store 读取持久化设置并恢复到 App 字段」提取为 `restorePreferences(st *store.Store) (initialTab tabID, fmtPref formatPreference, rightCollapsed bool, rightMode rightPanelMode, depth playlistDepth, listCursor, trackCursor int, playlistID string)`（或返回结构体 `restoredPrefs`），保持解析顺序与回退语义完全一致。
- 将「根据曲目与会话预置 currentTrack/cursor/marquee」提取为 `app.seedLibraryTracks(tracks []library.Track, sess *SessionState)`。
- 新增单测：`restorePreferences` 覆盖空库默认值、非法 `last_active_tab` 回退、歌单 track 层级与 list 层级恢复、非法数字光标回退；`seedLibraryTracks` 覆盖空曲目、按 LastTrackID 定位与 cursor 定位、不存在的 LastTrackID。
- 不改变对外签名 `NewApp(...)` 与启动顺序/输出。

## Impact

- 能力：`settings-session` / `app-shell` 契约不变；`skip_specs: true`。
- 文件：`internal/tui/new_app.go`、新增测试（`new_app_test.go`）。
- 风险：纯重构，必须用 golden 渲染与全部 TUI 测试验证无差异。
