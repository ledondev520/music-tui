# Tasks

## 1. 实现

- [x] 1.1 `saveSession` nil-player 分支
- [x] 1.2 `adjustVolume`、`cmdTogglePause`、`actionMediaStop` nil 守卫
- [x] 1.3 新增 nil-player 测试

## 2. 验证

- [x] 2.1 `gofmt / go vet / go test ./... / go test -race`
- [x] 2.2 `openspec validate guard-nil-player --strict`
