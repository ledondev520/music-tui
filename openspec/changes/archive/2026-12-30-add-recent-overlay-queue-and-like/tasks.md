## 1. 实现

- [x] 1.1 抽出共享入队反馈逻辑，`enqueueCursor` 复用；浮层处理 `queue.append`/`queue.insert_next`/`library.like`。
- [x] 1.2 注册表绑定与 footer 槽位更新；`go generate ./...` 回填 README。

## 2. 验证

- [x] 2.1 新增 recent 浮层入队/收藏/重复/空历史 footer 测试，刷新 golden（footer 变化）。
- [x] 2.2 gofmt、go generate、go vet、go test、-race、golangci-lint、openspec validate --all --strict。

## 3. 归档

- [x] 3.1 更新 CHANGELOG，归档并 squash 提交。
