## Why

队列面板支持 `j/k`、`g/G` 与 `x`/`C`，但曲库列表已支持的 `PgDn / Ctrl+D` 与 `PgUp / Ctrl+U`（`nav.page_down` / `nav.page_up`）在队列浮层中未绑定；队列较长时只能逐行移动。同时 `keybinding-system` 规格约定翻页动作由注册表解析，但队列 scope 缺少对应绑定。

## What Changes

- 队列浮层 scope（`overlay.queue`）绑定 `nav.page_down`（`PgDn` / `Ctrl+D`）与 `nav.page_up`（`PgUp` / `Ctrl+U`），按浮层可见体高度翻页并保持光标可见。
- 队列动作处理支持这两个动作（夹紧到队列范围并滚动浮层）。
- 新增测试覆盖翻页步长、边界与清空/移除后的光标。
- 回填 README 生成块与帮助浮层（注册表驱动，无需手写）。

## Capabilities

- `playback-queue`：队列面板支持翻页导航。
- `keybinding-system`：注册表在队列 scope 绑定翻页动作。

## Impact

- 文件：`internal/tui/keymap.go`、`internal/tui/queue.go`、`internal/tui/phase3_test.go`（或新增测试）、`README.md`（生成）、`openspec/specs/playback-queue/spec.md`、`openspec/specs/keybinding-system/spec.md`（通过 delta）。
- 不受影响：队列入队/消费/生命周期、其他 scope 的翻页绑定。
