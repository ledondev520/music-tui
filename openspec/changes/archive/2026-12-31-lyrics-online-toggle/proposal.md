# Proposal: lyrics-online-toggle

## Why

歌词提供链固定为「本地 `.lrc` → 缓存 lrclib.net 在线兜底」，用户无法关闭在线查询：离线环境、隐私敏感或网络很差时每次切歌都会尝试在线请求（最长 10 秒超时）。成熟播放器与字幕工具通常在设置里提供「在线歌词开关」。`buildLyricsProvider` 的注释已写明它「can be rebuilt later when the user changes provider settings」，但从未接线。

## What Changes

- 设置浮层新增字段「在线歌词」开关（`settingsFieldOnlineLyrics`，在「曲库排序」之后；`B` 值 `On` / `Off`，默认 On），读取/写入持久化设置 `lyrics_online`（`store.KeyLyricsOnline`，`"1"`/`"0"`，缺省按 On）。
- `buildLyricsProvider()` 依据该设置构建：On 时保持现有 `LocalLRCProvider → CachedProvider(LrcLibProvider)` 链；Off 时仅返回 `LocalLRCProvider`（缓存也不再读取，不发起任何在线或缓存网络路径）。启动时 `NewApp` 读取设置构建 provider；在设置浮层切换开关后立即重建当前 `App.provider`，并清空当前曲目的歌词加载状态后对当前播放曲目重新加载（切回 On 时也会尝试在线兜底）。切换 SHALL NOT 重启播放或改变播放位置。
- 规格：`lyrics-providers` 新增「在线歌词开关」需求；`settings-session` 补充设置浮层字段说明；README 设置与歌词小节说明；帮助/设置 golden 刷新。

## Capabilities

- `lyrics-providers`
- `settings-session`

## Impact

- `internal/store/settings_keys.go`（新 key）、`internal/tui/model.go`（settingsField / settingsRow 枚举与 plan）、`internal/tui/state.go`（`lyricsOnline bool` 状态）、`internal/tui/new_app.go`（读取设置）、`internal/tui/actions_settings.go`（toggle + 重建 provider + 重载歌词）、`internal/tui/render_overlays.go`（渲染行）、`internal/tui/keys_settings.go`（激活切换）、i18n（`settings_online_lyrics_label`、`settings_online_lyrics_on/off`）、README 与 golden、新测试 `lyrics_online_toggle_test.go`。
