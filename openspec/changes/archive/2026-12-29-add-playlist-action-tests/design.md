# Design

用 `store.Open(t.TempDir()/test.db)` 构造真实 store，配合 `App{st: st}` 调用 cmd；`shellSplit` 为纯函数表驱动测试。
