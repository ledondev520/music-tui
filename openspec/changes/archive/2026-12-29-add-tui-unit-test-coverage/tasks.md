# Tasks

## 1. 补测试

- [x] 1.1 覆盖 `clampVolume`、`cmdNextPlayMode`、`cmdRetroUp`/`cmdRetroDown` 边界
- [x] 1.2 覆盖分组视图：`cycleLibraryView`（有/无查询）、`enterGroup`/`exitDrilldown`、`jumpToPlayingGroup`、`syncSearchLibraryView`、`groupTitle`/`groupSubtitle`
- [x] 1.3 覆盖 `cmdPlayPrev` 空列表/回绕状态计算

## 2. 验证

- [x] 2.1 `gofmt / go vet / go test ./... / go test -race`（排除 audio）
- [x] 2.2 `openspec validate add-tui-unit-test-coverage --strict`
