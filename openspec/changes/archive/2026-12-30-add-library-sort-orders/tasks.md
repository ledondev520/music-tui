## 1. 排序模型

- [x] 1.1 `internal/library/sort.go`: 新增 `SortOrder`、`SortTracks`、`sortOrderKey`/比较器；`SortByArtistAlbum` 委托 `SortTracks`。
- [x] 1.2 `internal/library/sort_test.go`: 各排序顺序、缺失年份/时长、格式质量、稳定性与既有测试验证（`go test ./internal/library`）。

## 2. 状态与持久化

- [x] 2.1 `internal/store/settings_keys.go`: `KeySortOrder`；`internal/tui/state.go`/`model.go`: `sortOrder` 字段与 key/parse 辅助；`new_app.go`: 偏好吗恢复与启动排序。
- [x] 2.2 `actions_filter.go`/`update.go`: 排序后重建 `trackPosByID`/过滤/分组失效；重扫后保持当前排序。

## 3. 键位与交互

- [x] 3.1 `keymap.go`: `library.cycle_sort` → `o`（本地曲库作用域）；`i18n.go` 中英文案；`keys_tracklist_shared.go`: `cycleSortOrder` 光标保持与状态提示。
- [x] 3.2 测试：`internal/tui/sort_order_test.go`（键位解析、循环、持久化、启动恢复、重扫排序、光标跟随、分组刷新、Ascii 提示）；刷新 `help.golden` 与 profile 快照。

## 4. 文档与门禁

- [x] 4.1 `go generate ./...` 回填 README；手动更新功能表排序行；CHANGELOG [Unreleased]。
- [x] 4.2 门禁：`gofmt -l cmd internal`、`go build ./...`、`go vet ./...`、`go test ./...`、`go test -race ...`、`golangci-lint run ./...`、`openspec validate add-library-sort-orders --strict`、归档后 `openspec validate --all --strict`。
