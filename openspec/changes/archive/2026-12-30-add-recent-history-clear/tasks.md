## 1. 存储层

- [x] 1.1 `Store.ClearHistory()` 及单测（清空全部、空表幂等、不影响 tracks/playlists）。
- [x] 验证：`go test ./internal/store/...`

## 2. TUI

- [x] 2.1 注册 `replay.clear` → `C`；footer 动态（空历史仅 Close）；`handleRecentAction`/`Update` 处理清空并显示状态栏反馈；双语文案。
- [x] 2.2 测试：清空浮层内容与空态、清空后重新播放再记录、Ascii 无色渲染、footer 空态规则；README 生成表回填。
- [x] 验证：`gofmt`、`go generate ./...`、`go vet`、`go test ./...`、`-race`、`golangci-lint`

## 3. 归档

- [x] 3.1 更新 `playback-history` / `keybinding-system` specs、CHANGELOG，`openspec validate --all --strict`（13 项），归档并 squash 提交；刷新 colour-profile 快照。
