# Proposal

## Why

`internal/lyrics/cache.go` 的 `save` 用固定临时名 `path + ".tmp"` 写缓存再 rename。两个并发查询同一曲目（如快速切歌返回同一曲目，或未来多 goroutine 调用）会互相覆盖同一临时文件：一个 goroutine 的 `WriteFile` 可能截断另一个正在写的文件，导致 rename 后的 JSON 损坏或 `WriteFile` 失败。`os.CreateTemp` 生成唯一临时名可消除该竞态；这是标准原子写模式（temp + rename）。

## What Changes

- `CachedProvider.save` 改用 `os.CreateTemp(filepath.Dir(path), ".cache-*.tmp")`，写完后 `Close`、`Rename`，失败时清理临时文件。
- 保持缓存格式、TTL、负缓存行为不变。
- 新增并发写测试（`t.TempDir()` 下多 goroutine 同时 save 同一 key，断言最终文件可解析）。

## Capabilities

无（内部实现加固，行为保持）。

## Impact

- 仅 `internal/lyrics/cache.go` 与 `internal/lyrics/cache_test.go`。
