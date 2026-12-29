# Design

- 复用 `playlist_test.go` 现有的测试 store 构造方式（`newTestStore` 或 `Open(":memory:")`）；先读现有辅助函数再写。
- 每个用例独立 store 实例，避免相互污染。
