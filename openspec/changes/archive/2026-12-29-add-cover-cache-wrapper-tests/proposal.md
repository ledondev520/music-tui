## Why

`getCoverArt` 覆盖率 37.5%：只验证了无封面占位符缓存。真实封面路径——内存 `CoverArt` 渲染与缓存命中、`CoverPath` 懒加载并回写 `CoverArt`、损坏图片回退占位符、尺寸变化后重新渲染——均未覆盖。

`buildLyricsProvider` 0% 覆盖：本地 + 在线缓存链的构造顺序与不可用时回退未验证。

## What Changes

- 新增 `internal/tui/cover_cache_test.go`：
  - 构造带 PNG `CoverArt` 的当前曲目，断言首次 `getCoverArt` 返回含 `▀` 的渲染并写入缓存字段；同尺寸二次调用返回同一字符串且 `coverPlaceholder == false`；改变尺寸重新渲染。
  - 仅设置 `CoverPath`（可读 PNG 文件），断言懒加载后写回 `CoverArt` 并返回渲染。
  - 无法解码的 `CoverArt` 回退占位符并标记 `coverPlaceholder`；缺失 `CoverPath` 也回退。
  - `syncLyricsActive` 在 browse 过期且行号变化时清除 `browseCenterIdx`。
  - `buildLyricsProvider` 返回 `ChainProvider`，首项为 `LocalLRCProvider`。
- 不改生产代码。

## Impact

- 能力：`library-ingestion` / `lyrics-providers` 契约不变；`skip_specs: true`。
- 文件：新增 `internal/tui/cover_cache_test.go`。
