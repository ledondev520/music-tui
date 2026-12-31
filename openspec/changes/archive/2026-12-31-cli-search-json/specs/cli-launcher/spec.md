## ADDED Requirements

### Requirement: 搜索 JSON 命令行

命令行 SHALL 支持 `--search-json <查询>`：打开本地数据库后按与 `--search` 相同的查询语义与曲库默认排序输出 JSON 数组（无匹配为 `[]`），每项含 `id`、`artist`（清除控制字符、为空回退专辑艺术家）、`title`、`album`、`path`、`duration_ms`（毫秒）与 `format`（未知为 `Unknown`）。空查询或与其他一次性模式（含 `--search`、`--search-queue`、`--export-out`）同时提供时 SHALL 以退出码 2 退出并输出可读错误；读取失败时 SHALL 输出可读错误并以 1 退出；SHALL NOT 启动 TUI、初始化音频或修改数据。

#### Scenario: 输出搜索 JSON

- **WHEN** 曲库含标题为 Night Train（艺术家 Oscar，专辑 Night）与 Night and Day（艺术家 Cole，专辑 Night）的两首曲目，用户运行 `music-tui --search-json "t:night"`
- **THEN** 输出可解析的 JSON 数组，顺序与 `--search "t:night"` 相同，每项含 id、artist、title、album、path、duration_ms、format 字段
- **AND** 退出码为 0

#### Scenario: 无匹配与空查询

- **WHEN** 查询不匹配任何曲目时运行 `--search-json "zzz"`
- **THEN** 输出 `[]` 并退出 0
- **WHEN** 查询为空白
- **THEN** 以 2 退出并输出可读错误

#### Scenario: 模式冲突

- **WHEN** 同时传入 `--search-json` 与 `--search`、`--search-queue`、`--export-out /tmp/x.m3u` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误
