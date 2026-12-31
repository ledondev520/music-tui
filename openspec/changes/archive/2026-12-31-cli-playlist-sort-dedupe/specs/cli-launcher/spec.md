## ADDED Requirements

### Requirement: 歌单排序命令行

命令行 SHALL 支持 `-sort-playlist <名称>` / `--sort-playlist <名称>` 配合 `-sort-by <字段>` / `--sort-by <字段>`：打开本地数据库后按名称查找歌单（`favorites` 对应内置收藏歌单），用与 TUI 曲目列表相同的排序语义（字段 `artist_album`、`title`、`album`、`year`、`duration`、`format`、`added`，Tie 回退默认艺术家/专辑顺序）重排该歌单曲目并持久化，向标准输出打印 `Sorted N tracks in <名称> by <字段>` 后退出 0；空歌单只打印 `Sorted 0 tracks in <名称> by <字段>` 且不修改数据。两个选项必须成对出现，字段不属于允许集合、名称为空白、缺少配对选项或与其它一次性模式同时提供时 SHALL 作为参数错误退出非 0；歌单不存在或读写数据库失败时 SHALL 输出可读错误并退出非 0 且不修改歌单。该模式 SHALL NOT 启动 TUI、初始化音频或修改队列与播放状态。

#### Scenario: 按标题排序歌单

- **WHEN** 歌单 Road 含曲目 B、A、C，用户运行 `music-tui --sort-playlist Road --sort-by title`
- **THEN** Road 按标题升序持久化，标准输出打印 `Sorted 3 tracks in Road by title` 并退出 0

#### Scenario: 空歌单排序

- **WHEN** 歌单 Road 为空，用户运行 `--sort-playlist Road --sort-by year`
- **THEN** 打印 `Sorted 0 tracks in Road by year` 并退出 0，不改动数据库

#### Scenario: 非法字段或缺少配对

- **WHEN** 用户提供未知 `--sort-by genre`，或只提供 `--sort-playlist Road` 而无 `--sort-by`，或只提供 `--sort-by title`
- **THEN** 标准错误输出参数错误并退出非 0

#### Scenario: 歌单不存在

- **WHEN** 用户对不存在的歌单运行排序
- **THEN** 标准错误输出可读错误并退出非 0

### Requirement: 歌单复制命令行

命令行 SHALL 支持 `-copy-playlist <名称>` / `--copy-playlist <名称>` 与可选的 `-copy-to <新名称>` / `--copy-to <新名称>`：打开本地数据库后按名称查找歌单（`favorites` 对应内置收藏歌单），按 TUI 复制歌单语义创建包含相同仍存在曲目与顺序的新歌单——未提供 `--copy-to` 时名称取 `<原名> (copy)` 并按需追加递增数字后缀，提供时以该名称为基础并对重名追加数字后缀；向标准输出打印 `Copied <原名> to <新名>` 后退出 0。名称为空白、`--copy-to` 未配合 `--copy-playlist`、与其它一次性模式同时提供时 SHALL 作为参数错误退出非 0；歌单不存在或读写数据库失败时 SHALL 输出可读错误并退出非 0 且不创建新歌单。该模式 SHALL NOT 启动 TUI、初始化音频或修改队列与播放状态。

#### Scenario: 默认名称复制歌单

- **WHEN** 歌单 Road 含 2 首曲目且无同名副本，用户运行 `music-tui --copy-playlist Road`
- **THEN** 创建歌单 `Road (copy)` 含相同曲目与顺序，标准输出打印 `Copied Road to Road (copy)` 并退出 0

#### Scenario: 自定义名称复制

- **WHEN** 用户运行 `music-tui --copy-playlist Road --copy-to Backup`
- **THEN** 创建歌单 `Backup` 并打印 `Copied Road to Backup`

#### Scenario: 新名称重名递增

- **WHEN** 已存在名为 `Road (copy)` 的歌单且用户再次运行 `--copy-playlist Road`
- **THEN** 新歌单名为 `Road (copy 2)`（或既有递增规则的后缀）

#### Scenario: 参数错误与歌单不存在

- **WHEN** 用户只提供 `--copy-to X`，或复制不存在的歌单
- **THEN** 输出可读错误并退出非 0
