## Why

`internal/lyrics` 的 LRC/SRT 解析与缓存边缘路径仍无覆盖（覆盖率 83.2%，`ParseLRCString`/`PlainTextToLines` 通过 online 包间接覆盖，但 `parseSRT` 只在公开入口、`loadUSLT` 空/畸形情况、`cache.save` 失败分支、在线 provider 的 instrumental / 搜索无匹配 / 非 2xx 等分支没有直接断言）：

- `parseSRTTimestamp` 对缺失秒、非数字、逗号小数、超过 3 位小数、`.5` 短小数与越界小时的边界；
- `parseLRCReader` 仅包含元数据标签（`[ar:...]`）或空文件的行为（返回 `nil, nil`）；
- `stripHTMLTags` 未闭合 `<`、多个标签；
- `parseLRCLine` 无 `]` 的 `[` 开头行按纯文本处理；
- `CachedProvider` 读取损坏 JSON / 未到期负缓存 / 空 `cacheDir`；
- `LrcLibProvider.Fetch` 期望与 instrumental 命中时跳过搜索。
- `loadUSLT` 遇到无 USLT 帧的有效 ID3 文件。

## What Changes

- 新增 `internal/lyrics/parser_edge_test.go` 与 `internal/lyrics/online/lrclib_extra_test.go` 覆盖上述边界；
- 不改生产代码。

## Capabilities

- 无行为变化；`skip_specs: true`。

## Impact

- 文件：仅新增测试文件。
