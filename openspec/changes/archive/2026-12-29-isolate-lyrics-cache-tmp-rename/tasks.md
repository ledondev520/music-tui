# Tasks

## 1. 实现

- [x] 1.1 `CachedProvider.save` 改为 `os.CreateTemp` + `Rename` 原子写
- [x] 1.2 新增并发写同一缓存 key 的测试，断言文件可解析

## 2. 验证

- [x] 2.1 `gofmt / go vet / go test ./... / go test -race`（排除 audio）
- [x] 2.2 `openspec validate isolate-lyrics-cache-tmp-rename --strict`
