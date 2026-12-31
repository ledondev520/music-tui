## ADDED Requirements

### Requirement: 重复曲目报告命令行

命令行 SHALL 支持 `--duplicate-report`：打开本地数据库后按与歌单去重相同的歌曲身份（小写显示艺术家、专辑、标题）对全部曲目分组，仅输出含 2 条及以上曲目的组，每组一行 `<艺术家><TAB><专辑><TAB><标题><TAB><数量><TAB><最佳格式>`（组按艺术家、专辑、标题升序；最佳格式为组内音质最高曲目的格式，同音质取先出现者），最后打印 `<N> duplicate groups`（无重复为 `0 duplicate groups`）并退出 0。该模式与其他一次性模式互斥（退出 2）；SHALL NOT 启动 TUI、初始化音频或修改任何数据。

#### Scenario: 报告重复组

- **WHEN** 曲库含同一歌曲的 MP3 与 FLAC 两个版本，另有若干不重复曲目，用户运行 `music-tui --duplicate-report`
- **THEN** 输出一行包含该歌曲艺术家、专辑、标题、`2` 与 `FLAC`
- **AND** 最后一行打印 `1 duplicate groups` 并退出 0

#### Scenario: 无重复与冲突

- **WHEN** 曲库没有重复歌曲时运行 `--duplicate-report`
- **THEN** 只打印 `0 duplicate groups` 并退出 0
- **WHEN** 同时传入 `--duplicate-report` 与 `--duplicate-report-json` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 重复曲目报告 JSON 命令行

命令行 SHALL 支持 `--duplicate-report-json`：输出 JSON 数组（无重复为 `[]`），每项含 `artist`、`album`、`title`、`best_format` 与 `tracks`（组内曲目数组，每项含 `id`、`artist`、`title`、`album`、`path`、`format`、`duration_ms`、`size_bytes`，按曲库默认顺序排列）；分组身份、组排序与 `best_format` 规则同 `--duplicate-report`。该模式与其他一次性模式互斥（退出 2）；SHALL NOT 启动 TUI 或修改数据。

#### Scenario: 输出重复报告 JSON

- **WHEN** 曲库含同一歌曲的 MP3 与 FLAC 两个版本（ID 为 a 与 b），用户运行 `music-tui --duplicate-report-json`
- **THEN** 输出 1 项，`best_format` 为 `FLAC`，`tracks` 含 2 个对象且各自带 id、artist、title、album、path、format、duration_ms、size_bytes
- **AND** 退出码为 0

#### Scenario: 空报告

- **WHEN** 曲库没有重复歌曲时运行 `--duplicate-report-json`
- **THEN** 输出 `[]` 并退出 0
