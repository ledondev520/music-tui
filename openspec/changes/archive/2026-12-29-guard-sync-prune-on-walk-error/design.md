## Context

`SyncDir` 先遍历目录收集 `paths` 与 `existingPaths`，解析并 upsert 变化文件，最后调用 `PruneMissing(existingPaths)`。遍历回调对任何错误只记录 `firstErr` 并返回 nil，因此调用方无法区分「目录为空」和「目录根本读不到」。

## Goals / Non-Goals

- Goals：根目录或任意子目录遍历失败时，绝不基于不完整的文件集合删除曲目。
- Non-Goals：不改 `PruneMissing` 接口；不改变部分文件解析失败（文件存在且已列入 `existingPaths`）时的行为。

## Decisions

- 在 `SyncDir` 中以 `walkComplete := true` 开始遍历；`WalkDir` 回调 `err != nil` 时置为 false 并保留首个错误，继续返回 nil 以尽量收集其余可读路径。
- 仅在 `ctx.Err() == nil && walkComplete` 时调用 `PruneMissing`。与现有取消逻辑一致：只有确认完整的遍历才允许清理。
- 备选：仅在根目录 stat 失败时跳过 prune——子目录权限错误同样会把该子树误判为已删除，故对所有遍历错误保守跳过，否决仅根目录判断。

## Risks / Trade-offs

- 存在不可读子目录时，被删除的该子树曲目本次不会清理，需修复权限后再次同步；相比误删整个曲库是安全得多的默认。
