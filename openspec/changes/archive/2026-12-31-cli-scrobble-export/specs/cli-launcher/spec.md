## ADDED Requirements

### Requirement: Scrobble 导出命令行

命令行 SHALL 支持 `--scrobble-export`：打开本地数据库后读取播放历史（每曲最近一次播放），按播放时间从旧到新排序，每行打印 `艺术家<TAB>标题<TAB>专辑<TAB>播放时间`（UTC RFC3339，未知时间为 `-`，艺术家为空回退专辑艺术家），最后打印 `<N> plays`（空历史为 `0 plays`）并退出 0。该模式与其他一次性模式互斥（退出 2）；SHALL NOT 启动 TUI、初始化音频或修改任何数据。

#### Scenario: 导出历史记录

- **WHEN** 播放历史含曲目 a（艺术家 X，标题 Alpha，专辑 empty）于 2026-01-01T00:00:00Z 与曲目 c 于 2026-01-02T00:00:00Z，用户运行 `music-tui --scrobble-export`
- **THEN** 先输出 a 的记录 `X<TAB>Alpha<TAB><TAB>2026-01-01T00:00:00Z`，再输出 c 的记录
- **AND** 最后打印 `2 plays` 并退出 0

#### Scenario: 空历史与冲突

- **WHEN** 没有任何播放历史时运行 `--scrobble-export`
- **THEN** 只打印 `0 plays` 并退出 0
- **WHEN** 同时传入 `--scrobble-export` 与 `--scrobble-export-json` 或 `--history`
- **THEN** 以 2 退出并输出可读错误

### Requirement: Scrobble 导出 JSON 命令行

命令行 SHALL 支持 `--scrobble-export-json`：按播放时间从旧到新输出 JSON 数组（空历史为 `[]`），每项含 `artist`、`title`、`album` 与 `played_at`（UTC RFC3339 或 `null`）。该模式与其他一次性模式互斥（退出 2）；SHALL NOT 启动 TUI 或修改数据。

#### Scenario: 输出 Scrobble JSON

- **WHEN** 播放历史含 2 首曲目，用户运行 `music-tui --scrobble-export-json`
- **THEN** 输出可解析的 JSON 数组且 2 项按 `played_at` 升序排列，每项含 artist、title、album、played_at
- **WHEN** 历史为空时运行
- **THEN** 输出 `[]` 并退出 0
