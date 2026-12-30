## Why

`enqueue(id, front=true)` 通过 `append([]string{id}, a.ids...)` 在每次
“下一首播放”时分配一个新切片并复制整个队列；`popPlayableQueueID` 通过
`a.ids = a.ids[1:]` 反复前移底层指针，长期使用会把底层数组头部留下无法
回收的引用。两者在队列频繁增删时产生额外分配。

## What Changes

- `enqueue` 使用 `slices.Insert(a.ids, 0, id)` 或先 `append` 零值再
  `copy` 原地前移，在容量足够时不分配新数组；容量不足时由 `append` 扩容，
  不再构造临时 `[]string{id}` 切片。
- `popPlayableQueueID` 保留 `a.ids = a.ids[1:]`（队列通常很小，移动开销
  可忽略）但为避免长期驻留，当切片容量远大于长度（例如 > 64 且 cap > 4*len）
  时复制到新切片。

## Capabilities

无行为变化（`skip_specs: true`）。

## Impact

- `internal/tui/queue.go`：`enqueue` / `popPlayableQueueID`。
- 现有队列测试全部保持通过。
