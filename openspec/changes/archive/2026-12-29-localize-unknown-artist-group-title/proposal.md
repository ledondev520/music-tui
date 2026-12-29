## Why

界面语言为中文时，Albums / Artists 分组视图中缺少艺术家标签的曲目会归入一个标题显示为英文常量 `Unknown Artist` 的分组（曲目里的未知艺术家标签 `unknown_artist` 已本地化为「未知艺术家」，专辑视图的副标题也会本地化），分组标题与界面语言不一致。

## What Changes

- Artists 分组视图对未知艺术家分组标题使用当前语言的 `unknown_artist` 文案，与专辑视图未知专辑标题和副标题的本地化行为保持一致。

## Capabilities

- `app-shell`（修改）

## Impact

- 仅影响 `internal/tui/groups.go` 的分组标题显示与 `app-shell` 本地化规格。

## Non-Goals

- 不改变未标签曲目的分组键与分组内曲目顺序。
- 不改变曲目列表与播放器区域的未知艺术家本地化（已实现）。
