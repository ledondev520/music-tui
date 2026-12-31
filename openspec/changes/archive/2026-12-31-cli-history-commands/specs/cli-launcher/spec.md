## ADDED Requirements

### Requirement: 播放历史列出命令行

命令行 SHALL 支持 `-history` / `--history`：打开本地数据库后按最新在前的顺序输出最近播放曲目，每行 `艺术家<TAB>标题<TAB>路径<TAB>播放时间`（RFC3339，未知时间输出 `-`，艺术家为空回退专辑艺术家），最后打印 `<N> history entries`；空历史只打印 `0 history entries`，退出 0。命令行 SHALL 支持 `-top-played` / `--top-played`：按播放次数从高到低输出 `艺术家<TAB>标题<TAB>路径<TAB>播放次数`，最后打印 `<N> tracks`；无统计只打印 `0 tracks`，退出 0。两者互斥或与其它一次性模式同时提供时 SHALL 作为参数错误退出非 0；不得启动 TUI、初始化音频或修改数据；读取失败输出可读错误并退出非 0。帮助输出 SHALL 列出这两个选项。

#### Scenario: 列出最近播放

- **WHEN** 播放历史含两条记录（最新为艺术家 X 的曲目 A），用户运行 `music-tui --history`
- **THEN** 标准输出先打印曲目 A 的 `X<TAB>标题A<TAB>路径A<TAB>播放时间` 行，再打印较早的曲目 B 行，最后打印 `2 history entries`
- **AND** 退出码为 0 且不启动 TUI

#### Scenario: 空历史与空统计

- **WHEN** 没有任何播放历史或播放统计时分别运行 `--history` 或 `--top-played`
- **THEN** 分别只打印 `0 history entries` 或 `0 tracks` 并退出 0

#### Scenario: 列出最常播放

- **WHEN** 播放统计含曲目 A（5 次）与曲目 B（2 次），用户运行 `music-tui --top-played`
- **THEN** 标准输出按次数从高到低打印两行（末列为播放次数），最后打印 `2 tracks`
- **AND** 退出码为 0

#### Scenario: 互斥与参数错误

- **WHEN** 用户同时提供 `--history` 与 `--top-played`，或提供 `--history` 与 `--stats`
- **THEN** 标准错误输出参数错误并退出非 0

### Requirement: 播放历史导出命令行

`--export-out <路径>` 与 `--history` 或 `--top-played` 同时提供时 SHALL 不打印列表，而把对应曲目按相同顺序写出为扩展 M3U 文件（格式与歌单导出一致），向标准输出打印 `Exported N tracks to <路径>` 并退出 0；无条目时写出仅含 `#EXTM3U` 头的文件并同样退出 0。写出失败时 SHALL 向标准错误输出可读错误并退出非 0。`--export-out` 只能配合 `--export-playlist`、`--search`、`--history` 或 `--top-played`，否则 SHALL 作为参数错误退出非 0。导出模式 SHALL NOT 启动 TUI、初始化音频或修改任何数据。

#### Scenario: 导出历史

- **WHEN** 播放历史含曲目 A、B（A 最新），用户运行 `music-tui --history --export-out /tmp/h.m3u`
- **THEN** `/tmp/h.m3u` 按 A、B 顺序写出 M3U 内容，标准输出打印 `Exported 2 tracks to /tmp/h.m3u` 并退出 0

#### Scenario: 导出最常播放排行

- **WHEN** 播放统计含曲目 A（5 次）与曲目 B（2 次），用户运行 `music-tui --top-played --export-out /tmp/t.m3u`
- **THEN** `/tmp/t.m3u` 按 A、B 顺序写出 M3U 内容并打印 `Exported 2 tracks to /tmp/t.m3u`

#### Scenario: 缺少配合模式

- **WHEN** 用户只提供 `--export-out /tmp/x.m3u` 而未配合允许的列表或导出模式
- **THEN** 标准错误输出参数错误并退出非 0
