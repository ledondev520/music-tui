# Design: 修复 CHANGELOG 结构

## 决策

- 头部 8 条条目顺序保持现有自上而下（最新在前）：Shuffle playlist order、Remove single recent entry、Most-played overlay、Save queue as playlist、M3U playlist import、M3U playlist export、Duplicate playlist、Unified search prefixes；按提交时间位于 `Multi-token search`（21:35）与 `Seek status feedback`（20:17）之间。
- 说明行恢复为：`本文件遵循 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/) 格式，版本号遵循 [Semantic Versioning](https://semver.org/lang/zh-CN/)。`
- 校验测试放在 `cmd/genkeys/main_test.go`（已负责文档生成与 README 检查的包），只读取 `../../CHANGELOG.md`，校验结构而非具体内容。

## 备选

- 另建文档测试包：为单个校验引入新包过重。
- 在 CI 里用 shell 校验：逻辑难复用且本地不易跑，Go 单测更一致。
