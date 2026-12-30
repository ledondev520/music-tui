## 1. 状态与过滤

- [x] 1.1 `state.go`/`model.go`: `QueueState.qFiltered`/`qQuery`，`overlayQueueSearch` 枚举；`queue.go`: 显示映射与 `applyQueueFilter`/`clearQueueFilter`/`refreshQueueFilter`/`queueFilterVisible`，`clampQueueCursor` 改为显示长度。
- [x] 1.2 队列操作（remove/clear/move/play_sel/消费）经真实下标并用 `refreshQueueFilter` 同步。

## 2. 键位与输入

- [x] 2.1 `keymap.go`: `overlay.queue` 加入 `library.search` 与条件 `library.clear_filter`；`keys.go` `globalAction(actionSearch)`、`handleKey` 分派、`forwardToInput`；`keys_search.go` `handleQueueSearchAction`；`update.go` 转发。

## 3. 渲染

- [x] 3.1 `render_overlays.go` `renderQueueOverlay`: 搜索头、过滤 chip、空态、显示窗口；`render.go` 分派 `overlayQueueSearch`。

## 4. 测试与文档

- [x] 4.1 `queue_search_test.go`: 过滤、导航映射、移动/移除/播放选中、Esc 清除/关闭、chip、空态、Ascii 无色、重新打开保留过滤；刷新 golden 与 README；CHANGELOG。
- [x] 4.2 门禁：gofmt、build、vet、test、-race、golangci-lint、openspec validate。
