# Design

- 设置键：`internal/store/settings_keys.go` 新增 `KeyLyricsOnline = "lyrics_online"`，值 `"1"`（开）/`"0"`（关），其他/缺省视为开；辅助 `parseBoolSetting`/写回沿用 `a.saveSetting`。
- `App` / `LyricsState` 增加 `lyricsOnline bool`（`LyricsState` 已有 `provider`）。`NewApp` 在构建 provider 前读取设置（`st.GetSetting(store.KeyLyricsOnline)`，默认 true），调用 `buildLyricsProviderFor(online bool) lyrics.Provider`：
  - online=true：`&lyrics.ChainProvider{Providers: []lyrics.Provider{lyrics.LocalLRCProvider{}, lyrics.NewCachedProvider(online.NewLrcLibProvider(), cacheDir)}}`（与现有完全相同；cacheDir 解析失败时退回 local-only）；
  - online=false：`lyrics.LocalLRCProvider{}`。
  `buildLyricsProvider()` 保留为 `buildLyricsProviderFor(true)` 以兼容现有测试签名；`NewApp` 调 `buildLyricsProviderFor(appLyricsOnline)`。
- 设置浮层：`settingsField` 增加 `settingsFieldOnlineLyrics`（在 `settingsFieldSort` 之后、`settingsFieldCount` 之前）；`settingsRow` 增加 `settingsRowOnlineLyrics`；`settingsBodyPlan` 在 `settingsRowSort` 后追加 `settingsRowOnlineLyrics`；`settingsFieldRows` 映射。`keys_settings.go` `settingsActivateField()` 增加 `case settingsFieldOnlineLyrics: a.toggleLyricsOnline()`。
- `toggleLyricsOnline()`：`a.lyricsOnline = !a.lyricsOnline`；持久化 `saveSetting(store.KeyLyricsOnline, "1"/"0")`；`a.provider = buildLyricsProviderFor(a.lyricsOnline)`；若 `a.currentTrack != nil`，调用 `a.clearLyricsState()` 并把状态设为加载中（`a.lyricsLoading = true` 或现有字段，检查 `clearLyricsState` 与 `lyricsLoadedMsg` 流程）然后请求 `a.cmdLoadLyrics(*a.currentTrack)`（返回的 cmd 交给调用方，`settingsActivateField` 返回该 cmd）。不触碰播放器/播放位置/`currentTrack`。
- 渲染：`render_overlays.go` 在 sort 行后加 online 行：`label := fieldLabel(T("settings_online_lyrics_label"), ...)`；`value := T("settings_online_lyrics_on")` / off；`onlineLine := buildFieldLine(...)`；switch 增加 case。
- i18n：`settings_online_lyrics_label` = "Online lyrics" / "在线歌词"；`settings_online_lyrics_on` = "On" / "开"；`settings_online_lyrics_off` = "Off" / "关"。
- `clearLyricsState` 与 `lyricsLoading` 字段名以实际代码为准；`cmdLoadLyrics` 异步返回 `lyricsLoadedMsg`，gen 递增避免旧请求覆盖。切换后旧请求（如果有 in-flight）由 `cmdLoadLyrics` 内的 `netCancel()` 取消。
- Golden：`settings` 用例渲染新增一行，刷新设置相关 golden（settings + profile）。

## Verification

- 新测试 `lyrics_online_toggle_test.go`：默认 On 时 provider 为含在线链的 ChainProvider（2 providers）且 Off 时只有 1 个 LocalLRCProvider；切换持久化 `lyrics_online`；`NewApp` 读取 `"0"` 时构建 local-only；切换时当前曲目歌词重新加载（返回 cmd 非 nil）且 `currentTrack`/播放位置不变；设置浮层渲染 On/Off 文案。
- 刷新 golden；全套门禁；`openspec validate --all --strict`。
