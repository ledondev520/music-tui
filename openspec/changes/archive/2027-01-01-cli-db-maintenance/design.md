# Design: cli-db-maintenance

- `internal/store/db.go`:
  - `OrphanCounts() (OrphanReport, error)`：返回 `PlaylistTracks`、`PlayHistory`、`TrackStats`、`PlayLog`、`LyricsOffsets` 五类计数（`COUNT(*) ... WHERE track_id NOT IN (SELECT id FROM tracks)` 与 `SUBSTR(key, ?) NOT IN (SELECT id FROM tracks)`）。只读，不修改数据。
  - `PruneOrphans() (int, error)`：开启事务依次删除五类孤儿行，返回删除行总数（`RowsAffected` 累加）。与 `PruneMissing` 的收尾 SQL 保持同一口径，避免两处漂移；`PruneMissing` 改为调用共享语句（可选，保持行为一致）。
  - `Vacuum() error`：执行 `VACUUM`（独立语句，不能在事务内）。
- `cmd/music-tui/cli_stats.go`：`runDBOrphans(st, asJSON, stdout, stderr)`、`runPruneOrphans(st, dryRun, stdout, stderr)`、`runVacuumDB(st, dryRun, stdout, stderr)`。
- `cmd/music-tui/cli_args.go`：字段 `dbOrphans bool`、`dbOrphansJSON bool`、`pruneOrphans bool`、`vacuumDB bool`；flag + help；互斥模式组（`modeCount` 相同位置或 legacyCount）；dry-run 白名单加入 `pruneOrphansSet`、`vacuumDBSet`；冲突 switch 分支；return 字段。
- `cmd/music-tui/main.go`：在 `--check-db` 附近分发。
- README 命令行表增加三行；`main_test.go` flags 列表加入新标志，并新增测试 `main_db_maintenance_test.go`。

## 备选方案

- 复用 `--check-db` 附带孤儿清理：被否决——检查应为只读，清理需显式命令与 `--dry-run` 预览。
