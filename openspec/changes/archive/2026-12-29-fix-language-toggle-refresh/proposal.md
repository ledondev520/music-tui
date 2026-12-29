## Why

运行期在设置面板切换语言时，`settingsActivateField` 只刷新了输入框占位符，但仍有多处缓存了本地化文本的显示状态保持旧语言：

- 播放区的 `mqMeta`/`mqArtist` 在曲目缺少艺术家标签时显示本地化的 `unknown_artist` 文案；
- 歌单列表选中行使用 `mqPlRow` 滚动文本，内置收藏歌单显示本地化的 `playlist_favorites_name`；
- 歌单列表曲目数右列宽度缓存 `plListMaxColW` 基于 `playlist_track_count` 的本地化宽度计算。

这些缓存只在光标移动或数据重载时同步，切换语言后直到下一次交互前都会显示旧语言或列宽错位。

## What Changes

- 抽取 `App.setTrackMarqueeTexts()` 复用 `syncMarquees()` 中设置当前曲目滚动文本的逻辑（不重复清空封面缓存）。
- 新增 `App.refreshLocalizedUI()`：刷新输入占位符、当前曲目滚动文本、歌单列表选中行滚动文本，并重算 `plListMaxColW`。
- 语言切换分支改为调用 `refreshLocalizedUI()`。
- `syncPlaylistRowMarquee` 增加 `mqPlRow == nil` 保护，`syncRowMarquee` 增加 `mqRow == nil` 保护，避免手工构造的 `App` 刷新时 panic。
- 新增测试：切换语言后播放区未知艺术家文本、收藏歌单选中行文本、曲目数列宽均按新语言刷新；空曲目/空歌单时安全无 panic。
- 新增 `settings-session` 规格要求「运行期语言切换刷新本地化文本」。

## Capabilities

- `settings-session`：运行期语言切换后，所有缓存了本地化文本的显示状态立即刷新。

## Impact

- 文件：`internal/tui/keys_settings.go`、`internal/tui/render_cache.go`、`internal/tui/keys_handlers_test.go`。
- 不受影响：语言持久化、输入值、封面缓存、歌单数据。
