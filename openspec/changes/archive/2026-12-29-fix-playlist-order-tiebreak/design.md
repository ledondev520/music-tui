## Context

`playlists` 表主键是 `TEXT id`，SQLite 会为它建立索引；`ORDER BY created_at` 在时间相同时无二级键，查询计划可自由决定并列行顺序（通常依赖内部扫描顺序，不能保证稳定）。`created_at` 为整数秒，创建速度快时容易并列。

## Decisions

- 在 `ORDER BY` 追加 `p.rowid ASC` 作为稳定次级键：rowid 由 SQLite 自动维护、随插入递增，语义上等同「同秒创建时先创建的在前」。无需新增列或迁移。
- 不改 `EnsureFavorites` 的 `created_at = 0`：收藏歌单仍排在最前。

## Risks / Trade-offs

- 若未来表改为 WITHOUT ROWID 需要调整；当前 schema 是普通表，无此问题。
