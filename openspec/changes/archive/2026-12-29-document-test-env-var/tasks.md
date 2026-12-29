# Tasks

## 1. 修正测试与文档

- [x] 1.1 `internal/audio/player_test.go` 删除 `defaultTestMP3` 及回退，未设置环境变量时 `t.Skip`
- [x] 1.2 README 开发段补充 `MUSIC_TUI_TEST_MP3` 说明
- [x] 1.3 检查其它测试无硬编码个人路径

## 2. 验证

- [x] 2.1 `gofmt / go vet / go test ./...`
- [x] 2.2 `openspec validate document-test-env-var --strict`
