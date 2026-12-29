## Context

`formatDedupKey` 用于 lossless-first 去重，语义为 `toLower(DisplayArtist) + NUL + toLower(Album) + NUL + toLower(DisplayTitle)`，其中 `DisplayArtist()` 为空时返回 `"Unknown Artist"`，`DisplayTitle()` 为空时回退文件名去扩展名，二者均经 `SanitizeDisplayText`。

## Decisions

- 保持 `formatDedupKey` 语义逐字节一致：先求三段字符串（沿用 `DisplayArtist`/`Album`/`DisplayTitle`），用 `strings.Builder` 定容缓冲（总长 = 三段长度 + 2），写入小写折叠后的段与 `\x00`。
- 小写折叠优化：纯 ASCII 大写字节用 `c + ('a'-'A')` 原地写出，避免 `strings.ToLower` 的大写检测分支与额外分配；若段内含非 ASCII 字节则退回 `strings.ToLower` 后写入，保证 Unicode 语义与 `strings.ToLower` 一致。
- 备选：缓存每首曲目的 dedup key（按 `tracks` 与 formatPref 失效）。改动面更大且涉及 `LibraryState` 失效逻辑，收益不如直接降分配显著；本次先做分配优化。
- 测试：新增与旧实现（`strings.ToLower` 拼接）逐条对比的等价性测试（含空艺术家/空标题/Unicode 大小写）；基准记录 `BenchmarkApplyFilter10K/LosslessFirst`。
