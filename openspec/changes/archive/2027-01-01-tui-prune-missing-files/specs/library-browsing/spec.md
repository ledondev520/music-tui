## ADDED Requirements

### Requirement: 本地曲库清理缺失文件

本地曲库曲目列表层 SHALL 支持 `library.prune_missing`（`X`）：检查当前曲库全部曲目的路径，删除路径为空或磁盘已不存在的曲目并重新加载曲库列表（正在播放曲目被删除时停止播放并清理其状态）。至少删除一首时状态栏显示 `Removed N missing tracks` / `已移除 N 条缺失曲目`，没有缺失文件时显示 `No missing files` / `没有缺失文件` 且不改变曲库。帮助浮层与 README 键位表 SHALL 列出该绑定。

#### Scenario: 清理缺失文件

- **WHEN** 曲库有 2 首文件存在与 1 首文件已删除的曲目，用户在本地曲目列表按 `X`
- **THEN** 已删除文件的曲目从曲库移除，状态栏显示 `Removed 1 missing tracks`

#### Scenario: 没有缺失文件

- **WHEN** 曲库全部文件存在，用户在本地曲目列表按 `X`
- **THEN** 曲库不变且状态栏显示 `No missing files`
