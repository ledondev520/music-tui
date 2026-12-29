# Tasks

## 1. 修正 README

- [x] 1.1 更新功能特性表：格式支持、歌词、格式偏好、分组视图、队列、收藏歌单，修正全屏播放器描述
- [x] 1.2 更新依赖列表：标签读取改为 `dhowden/tag`，注明 `bogem/id3v2` 用于内嵌 USLT 歌词
- [x] 1.3 更新数据存储表：补充 `~/.cache/music-tui/lyrics/`
- [x] 1.4 核对 README 中快捷键生成块与当前注册表一致（对照 `go generate` 结果）
- [x] 1.5 更新标题简介：多格式与歌词

## 2. 验证

- [ ] 2.1 运行 `openspec validate fix-readme-drift --strict`
- [ ] 2.2 运行 `gofmt -l cmd internal`、`go vet ./...`、`go test ./...`（无代码改动确认仍全绿）

## Workflow follow-up

- 归档 `fix-readme-drift` 后 squash 合并到 `origin/master`。
