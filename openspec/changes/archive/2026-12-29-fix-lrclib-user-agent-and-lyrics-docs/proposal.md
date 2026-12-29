# Proposal

## Why

`internal/lyrics/online/lrclib.go` 的 `lrcLibUserAgent` 仍写 `music-tui/0.1 (https://github.com/eilianxiao/music-tui)`：模块路径已迁至 `github.com/lonsty/music-tui`，版本号 `0.1` 也是过期占位值，作为对外 HTTP 标识不符事实。同时 README 只有功能表一行提到歌词，缺少歌词来源优先级、离线缓存与时间偏移的使用说明。

## What Changes

- `lrcLibUserAgent` 改为 `"music-tui (https://github.com/lonsty/music-tui)"`。
- 将 `lrcLibBaseURL` 从 const 改为包级变量，便于 httptest 覆盖 `Fetch` 全链路；补 `Fetch` 精确匹配、搜索回退、404、超时测试。
- README 新增「歌词 / Lyrics」小节：来源顺序（本地 `.lrc`/`.srt`/内嵌 USLT → 在线缓存兜底）、30 天缓存、偏移快捷键、全屏浏览与定位。
- `lyrics-providers` spec 增加在线来源的 User-Agent 识别要求。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `lyrics-providers`: 在线请求标识使用当前仓库地址。

## Impact

- `internal/lyrics/online/lrclib.go`、`internal/lyrics/online/lrclib_test.go`、`README.md`、`openspec/specs/lyrics-providers/spec.md`。
