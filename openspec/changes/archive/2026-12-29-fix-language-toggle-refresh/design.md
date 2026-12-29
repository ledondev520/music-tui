## Context

`NewApp` 初始化各滚动条和列宽时使用当时的 `T(...)`；运行期只有设置面板语言字段会改变语言。当前语言分支仅刷新占位符。

## Decisions

- 把 `syncMarquees()` 中设置 `mqTitle`/`mqMeta`/`mqArtist`/`mqAlbum` 的 nil-safe 逻辑抽成 `setTrackMarqueeTexts()`；`syncMarquees()` 保留先清空 `coverRendered` 再调用它，语言切换只调用前者，避免无谓重建封面。
- `refreshLocalizedUI()` 依次调用 `refreshLocalizedPlaceholders()`、`setTrackMarqueeTexts()`、`syncPlaylistRowMarquee()`、`refreshPlListMaxColW()`。
- `syncPlaylistRowMarquee` 与 `syncRowMarquee` 对 nil marquee 直接返回，保持现有 `&App{}` 单元测试可用。
- 备选：每帧渲染时动态计算本地化文本——会破坏 marquee 滚动状态与缓存性能；否决。

## Risks / Trade-offs

- 当前正在播放的曲目艺术家为空时，封面缓存不受影响；滚动文本重置为完整文本从头开始滚动，属于预期刷新行为。
