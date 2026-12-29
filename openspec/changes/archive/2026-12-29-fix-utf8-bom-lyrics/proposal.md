## Why

`internal/lyrics/lrc.go` 的 LRC 与 SRT 解析器按行 `strings.TrimSpace`，但没有去除 UTF-8 BOM（`U+FEFF`）。带 BOM 的歌词文件（Windows 记事本等常见来源）会出现：

- LRC：首行以 `\ufeff[00:12.34]…` 开头，`strings.HasPrefix(raw, "[")` 为 false，整行被当作纯文本，丢失首句时间戳；若文件仅一行或首行是首句，首句时间戳会丢失。
- SRT：首块索引行为 `\ufeff1`，`strconv.Atoi` 失败，解析器跳过整个首块，丢失第一条字幕。

## What Changes

- 新增 `stripUTF8BOM(s string) string`：仅移除开头的 `\ufeff`（三字节 `EF BB BF`），其他位置不变。
- 在 `parseLRCReader` 的首行处理与 `parseSRT` 的首行处理（或统一在逐行读取循环中仅首行调用）中去除 BOM。
- 新增测试：带 BOM 的 LRC 首句、带 BOM 的 SRT 首块均正常解析；BOM 之后的文本保持不变。
- 更新 `lyrics-providers` 规格，补充 BOM 兼容场景。

## Capabilities

- `lyrics-providers`：本地 LRC 与 SRT 歌词文件开头的 UTF-8 BOM 被忽略，首行/首块正常解析。

## Impact

- 文件：`internal/lyrics/lrc.go`、`internal/lyrics/lrc_test.go`（或新增测试文件）。
- 不受影响：在线歌词解析（`ParseLRCString` 共用 `parseLRCReader`，自动受益）、无 BOM 文件行为。
