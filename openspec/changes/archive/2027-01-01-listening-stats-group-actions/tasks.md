# Tasks

## 1. 组行可选与操作

- [x] `internal/tui/listening_stats.go`：线性可选光标长度/夹紧/滚动、`listeningStatsCursorGroup`、`listeningStatsGroupTracks`、组行 `Enter` 播放、`e`/`E` 整批入队（带队列撤销）、`w` 导出、`a` 加入歌单、`L` 整组收藏切换；`render_listening_stats.go` 组行选中样式；`keys.go` `likeTarget`/`infoTarget` 组行分支与 `globalAction` `L` 分支；`actions_playlist.go` 与 `update.go` 整组收藏命令与消息处理；i18n 文案。
- [x] 测试：新增组行导航/播放/入队撤销/导出/加入歌单/整组收藏/信息测试，更新现有导航夹紧与选中相关断言。

## 2. 规格与文档

- [x] 更新 specs、`README.md`、`CHANGELOG.md`。
- [x] 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
