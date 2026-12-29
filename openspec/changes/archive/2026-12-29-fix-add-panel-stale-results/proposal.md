## Why

歌单内联「添加曲目」面板的搜索结果 `addResults` 保存的是对 `a.tracks` 的下标。启动/重载扫描在面板打开期间完成时，`scanDoneMsg` 会替换 `a.tracks` 并调用 `applyFilter()`，但没有重建 `addResults`：

- 新曲库比旧曲库小时，`renderAddTrackResults` 与 `handleAddTracksAction` 中的 `a.tracks[results[i]]` 直接越界 panic；
- 新曲库变大或顺序变化时，面板显示的行与实际曲目错位，回车切换加入的歌单曲目不一致。

## What Changes

- `scanDoneMsg` 重载曲库后，如果内联添加面板处于打开状态，调用 `applyAddFilter()` 按当前输入重建结果并夹紧光标。
- `renderAddTrackResults` 与 `handleAddTracksAction` 对 `addResults` 下标增加越界守卫，即使结果与曲库暂时不同步也不 panic。
- 新增测试：曲库缩小与增大后打开添加面板的结果刷新、光标夹紧与越界渲染安全。
- 更新 `library-ingestion` 规格「同步期间的交互与重入」增加场景。

## Capabilities

- `library-ingestion`：同步完成后已打开的添加曲目面板刷新结果且不越界。

## Impact

- 文件：`internal/tui/update.go`、`internal/tui/render_tab_playlist.go`、`internal/tui/keys_playlist.go`、`internal/tui/update_test.go`（或新增测试文件）、`openspec/specs/library-ingestion/spec.md`（通过 delta）。
- 不受影响：本地库搜索、歌单曲目命令、正常添加/移除流程。
