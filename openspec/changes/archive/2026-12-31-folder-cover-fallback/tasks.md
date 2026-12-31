# Tasks

## 1. 实现

- [x] 1.1 `internal/library/scanner.go`：`findSidecarCover` 与内嵌缺失时的兜底读取。
- [x] 1.2 `README.md`：封面说明补充同目录封面文件。

## 2. 测试与验证

- [x] 2.1 `internal/library/library_test.go`：兜底、内嵌优先、大小写不敏感、无封面。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
