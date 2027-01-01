## ADDED Requirements

### Requirement: 专辑列表命令行

命令行 SHALL 支持只读模式 `--list-albums` / `--list-albums-json`：按与 TUI 专辑视图相同的分组键（专辑艺术家回退艺术家后大小写不敏感，加专辑名大小写不敏感）聚合曲库。文本每组输出 `艺术家<TAB>专辑<TAB>曲目数<TAB>总时长毫秒<TAB>最佳格式`，摘要行 `<N> albums`；JSON 数组每项含 `artist`、`album`、`tracks`、`duration_ms`、`best_format`（空曲库为 `[]`）。默认顺序为曲库默认排序下各专辑首次出现的顺序；`--sort-by` 支持 `artist`、`album`、`tracks`（降序）、`duration`（降序），同值保持原顺序。

#### Scenario: 列出专辑

- **WHEN** 曲库含 Miles 的专辑 Kind（两首）与 Bill 的专辑 Portrait（一首），用户运行 `music-tui --list-albums`
- **THEN** 输出两行 `艺术家<TAB>专辑<TAB>曲目数<TAB>总时长毫秒<TAB>最佳格式` 与摘要 `2 albums` 并退出 0
- **WHEN** 用户运行 `music-tui --list-albums-json --sort-by tracks --limit 1`
- **THEN** 输出仅含 Kind 的单元素 JSON 数组且 `tracks` 为 2

### Requirement: 艺术家列表命令行

命令行 SHALL 支持只读模式 `--list-artists` / `--list-artists-json`：按曲目艺术家（回退专辑艺术家）聚合曲库。文本每组输出 `艺术家<TAB>专辑数<TAB>曲目数<TAB>总时长毫秒`，摘要行 `<N> artists`；JSON 数组每项含 `artist`、`albums`、`tracks`、`duration_ms`（空曲库为 `[]`）。默认按艺术家名（大小写不敏感）升序；`--sort-by` 支持 `name`、`albums`（降序）、`tracks`（降序）、`duration`（降序），同值保持原顺序。

#### Scenario: 列出艺术家

- **WHEN** 曲库含 Miles（专辑 Kind/Someday，两首）与 Bill（专辑 Portrait，一首），用户运行 `music-tui --list-artists`
- **THEN** 输出两行 `艺术家<TAB>专辑数<TAB>曲目数<TAB>总时长毫秒` 与摘要 `2 artists` 并退出 0
- **WHEN** 用户运行 `music-tui --list-artists-json --sort-by albums`
- **THEN** JSON 数组按 `albums` 降序排列，Miles 在首位

### Requirement: 分组列表查询排序截断与约束

专辑列表与艺术家列表四种模式均 SHALL 支持 `--query <查询>` 按分组字段（专辑：艺术家与专辑名；艺术家：艺术家名与成员专辑名）以共享子串分词规则过滤，支持 `--limit <N>` 截断（先过滤、排序再截断），`--sort-by` 候选分别限于各自支持的字段且 `--completion` 的 `--sort-by` 候选包含 `artist` 与 `albums`。未知 `--sort-by` 字段、负 `--limit`、空白 `--query` 或与其他一次性模式同用 SHALL 以退出码 2 退出并输出可读错误；每种模式与其他模式互斥；帮助输出 SHALL 列出全部四个选项。

#### Scenario: 查询过滤

- **WHEN** 用户运行 `music-tui --list-artists --query miles`
- **THEN** 只输出 Miles 一行，摘要为 `1 artists`
- **WHEN** 用户运行 `music-tui --list-albums --query kind`
- **THEN** 只输出 Kind 一行，摘要为 `1 albums`

#### Scenario: 非法参数与互斥

- **WHEN** 用户运行 `--list-albums --sort-by name`、`--list-artists --limit -1`、`--list-artists --query " "`、`--list-albums --stats` 或 `--list-albums --list-artists`
- **THEN** 以 2 退出并输出可读错误
