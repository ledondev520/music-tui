## Why

`store.SyncDir` 在遍历音乐目录后无条件调用 `PruneMissing(existingPaths)`。当音乐根目录不存在、被卸载或不可读时，`WalkDir` 回调收到错误并记录 `firstErr`，但 `paths` 为空、`existingPaths` 为空，随后 prune 会把数据库里全部曲目以及歌单引用删光。用户临时拔掉移动硬盘、修改目录名或挂载失败后启动应用，曲库元数据与收藏/歌单会被静默清空。

## What Changes

- `SyncDir` 记录遍历是否完整：`WalkDir` 回调收到任何错误（根目录不存在、子目录不可读等）时标记为不完整；不完整遍历结束后跳过 `PruneMissing`，仅返回错误与已成功处理的增删改计数。
- 新增测试：根目录不存在时已有曲目保留、`deleted == 0`、返回错误；根路径是普通文件时同样不清理。
- 规格 `library-ingestion` 增加「遍历不完整时不清理」需求。

## Capabilities

- `library-ingestion`：明确遍历出现错误时不得清理曲目记录。

## Impact

- 文件：`internal/store/sync.go`、`internal/store/sync_test.go`、`openspec/specs/library-ingestion/spec.md`（通过 delta）。
- 不受影响：正常完整遍历下的缺失文件清理、歌单孤儿引用清理（仍只在 prune 中执行）、取消路径。
