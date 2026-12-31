## ADDED Requirements

### Requirement: 数据路径命令行

命令行 SHALL 支持 `--paths`：打开本地数据库后逐行打印 `data_dir<TAB><数据目录>`、`db_path<TAB><数据库文件>`、`cover_cache_dir<TAB><封面缓存目录>`、`lyrics_cache_dir<TAB><歌词缓存目录>` 与 `music_dir<TAB><设置中的音乐目录或空>`，路径遵循 `XDG_DATA_HOME` / `XDG_CACHE_HOME`，退出 0。该模式与其他一次性模式互斥（退出 2）；SHALL NOT 启动 TUI、初始化音频或修改设置。

#### Scenario: 打印路径

- **WHEN** 用户设置 `XDG_DATA_HOME=/tmp/d`、`XDG_CACHE_HOME=/tmp/c` 且未设置音乐目录，运行 `music-tui --paths`
- **THEN** 输出五行依次为 `data_dir<TAB>/tmp/d/music-tui`、`db_path<TAB>/tmp/d/music-tui/music-tui.db`、`cover_cache_dir<TAB>/tmp/c/music-tui/covers`、`lyrics_cache_dir<TAB>/tmp/c/music-tui/lyrics`、`music_dir<TAB>`
- **AND** 退出码为 0

#### Scenario: 模式冲突

- **WHEN** 同时传入 `--paths` 与 `--paths-json` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 数据路径 JSON 命令行

命令行 SHALL 支持 `--paths-json`：输出一个 JSON 对象，含字符串字段 `data_dir`、`db_path`、`cover_cache_dir`、`lyrics_cache_dir` 与 `music_dir`（设置未提供音乐目录时为空字符串），路径遵循 `XDG_DATA_HOME` / `XDG_CACHE_HOME`，退出 0。该模式与其他一次性模式互斥（退出 2）；SHALL NOT 启动 TUI 或修改数据。

#### Scenario: 输出路径 JSON

- **WHEN** 用户已设置音乐目录 `/music/lib` 并运行 `music-tui --paths-json`
- **THEN** 输出可解析的 JSON 对象，五个字段均为字符串且 `music_dir` 为 `/music/lib`
- **AND** `db_path` 以 `/music-tui.db` 结尾
