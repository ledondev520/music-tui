## Why

`global.reload` 在设置编辑态之外触发全库重扫时，会清空临时状态消息并设置为持久 reload 提示，但重扫完成后若用户此前在搜索框输入了查询或歌单内联命名输入仍在打开，输入框与过滤条件保持原样——这不是缺陷。真正的问题是：`reloadLibrary` 在扫描进行中（`a.loading == true`）直接返回 nil 且不提示；用户按 `Ctrl+R` 没有任何反馈，与之对应的“同一时间最多运行一个同步任务、忽略手动重入”规格未在界面层面给出提示。

## What Changes

- 扫描进行中再次触发 `global.reload` 时保持忽略（不启动新同步、不取消在途任务），并在状态栏复用扫描中提示，让用户知道按键已生效。

## Capabilities

- `app-shell`（修改）

## Impact

- 仅影响 `internal/tui/keys.go` 的 `reloadLibrary` 与 `app-shell` 规格。

## Non-Goals

- 不改变设置编辑态 `global.reload` 的目录校验与重扫流程（重扫仍按 `reloadLibrary` 的自然行为处理）。
- 不改变搜索/命名输入态禁止重扫的既有规则。
