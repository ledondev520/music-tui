# Tasks

## 1. 实现

- [x] 1.1 两个 lossless-first 分支改为单次 key + bool 标记输出
- [x] 1.2 新增等价性测试（重复曲目不同格式，顺序稳定）
- [x] 1.3 基准对比前后

## 2. 验证

- [x] 2.1 `gofmt / go vet / go test ./... / go test -race`
- [x] 2.2 `openspec validate optimize-lossless-first-filter --strict`
