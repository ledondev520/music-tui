# Design

- `cliArgs` 增加 `importQueue string`；flag `--import-queue`（String），`flagProvided` 判定；空白值报 `--import-queue requires a path` 退出 2；计入 `modeCount`，冲突消息 `--import-queue cannot be combined with other modes`。
- `runImportQueue(st, path, stdout, stderr) int`：`library.ParseM3U(path)` 得到路径列表（相对路径已按文件目录解析）；复用 `runQueueTracks` 的核心：抽出 `appendTracksToQueue(st, tracks []library.Track, ids []string) (int, error)` 或直接构造匹配：读 `AllTracks` 建 `byPath` 映射（清理路径），遍历 M3U 路径 → 匹配到的 ID 按顺序去重追加到 `store.KeyQueueIDs` JSON；未匹配路径静默跳过（与 `--import-playlist` 语义一致：只导入命中曲目）。输出 `Queued N tracks`。
- 可在 `runQueueTracks` 中抽出 `appendQueueIDs(st, ids) (int, error)` 供两处共用（`runQueueTracks` 负责校验路径 → ids；`runImportQueue` 负责解析 M3U → 匹配 ids）。
- 帮助文本一行；README 功能表更新。

## Verification

- `main_test.go`: 解析/帮助/冲突/空白；runImportQueue 从 M3U 追加曲目（顺序、去重已在队列、跳过未知路径、相对路径）、文件缺失报错且不改队列。
- 全套门禁。
