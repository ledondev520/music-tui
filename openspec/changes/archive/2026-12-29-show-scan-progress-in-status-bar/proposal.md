## Why

规格要求同步进行中状态栏显示扫描进度，`store.SyncDir` 也提供了 `onProgress(done, total)` 回调，但 `cmdSyncLibrary` 传入 nil，状态栏在扫描期间只有静态的“正在扫描音乐库…”，大型曲库首次扫描时用户无法判断进度与耗时。

## What Changes

- 扫描任务把已处理文件数与总文件数通过进度消息回报给界面（节流后发送），状态栏扫描中提示显示 `已处理/总数`；扫描完成后清除进度并恢复既有结果提示。

## Capabilities

- `library-ingestion`（修改）

## Impact

- 影响 `internal/tui/actions_sync.go`、`internal/tui/app.go`（发送函数字段）、`internal/tui/update.go`、`internal/tui/render_statusbar.go`、`internal/tui/i18n.go` 与 `library-ingestion` 规格。

## Non-Goals

- 不改变 `store.SyncDir` 的同步算法与回调语义。
- 不新增图形进度条等布局改动。
