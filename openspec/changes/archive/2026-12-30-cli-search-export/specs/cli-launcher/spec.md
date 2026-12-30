## MODIFIED Requirements

### Requirement: 歌单导出命令行

命令行 SHALL 支持 `-export-playlist <名称>` / `--export-playlist <名称>` 与可选的 `-export-out <路径>` / `--export-out <路径>`：提供歌单名称时，应用 SHALL 在打开本地数据库后按名称查找歌单（名称 `favorites` 或本地化收藏名对应内置收藏歌单），把该歌单导出为 M3U 文件到指定路径（未指定时使用数据目录 `exports/<安全化歌单名>.m3u`），向标准输出打印包含曲目数与导出路径的一行摘要后退出 0；歌单不存在或写出失败时 SHALL 向标准错误输出可读错误并退出非 0。该模式 SHALL NOT 启动 TUI、初始化音频或加载会话；未提供 `-export-playlist` 却提供 `-export-out` SHALL 作为参数错误退出非 0。帮助输出 SHALL 列出这两个选项。

#### Scenario: 导出到指定路径

- **WHEN** 用户运行 `music-tui --export-playlist Road --export-out /tmp/road.m3u`
- **THEN** `/tmp/road.m3u` 写出该歌单的 M3U 内容
- **AND** 标准输出打印摘要并退出 0
- **AND** 不启动 TUI

#### Scenario: 歌单不存在

- **WHEN** 用户运行 `music-tui --export-playlist Missing`
- **THEN** 标准错误输出可读错误
- **AND** 退出码非 0

#### Scenario: 缺少歌单名称

- **WHEN** 用户只提供 `--export-out /tmp/x.m3u`（未同时提供 `--export-playlist` 或 `--search`）
- **THEN** 输出参数错误并退出非 0

#### Scenario: 导出收藏歌单

- **WHEN** 用户运行 `music-tui --export-playlist favorites`
- **THEN** 导出内置收藏歌单的内容

### Requirement: 曲库搜索命令行

命令行 SHALL 支持 `-search <查询>` / `--search <查询>` 与 `-search-queue <查询>` / `--search-queue <查询>`，查询采用与 TUI 列表搜索相同的语义（字段前缀、多词 AND、引号短语、大小写不敏感）。应用打开本地数据库后按曲库默认排序遍历：`--search` 每首匹配曲目打印一行 `艺术家<TAB>标题<TAB>路径` 并最后打印 `Matched N tracks`（与 `--export-out <路径>` 组合时改为写出 M3U 文件，见搜索导出要求）；`--search-queue` 按同一顺序把匹配曲目追加到持久化队列末尾（跳过已在队列的 ID）并打印 `Queued N tracks`。两者均退出 0 且不启动 TUI、不初始化音频、不修改会话播放状态。空查询、两选项互斥或与除搜索导出外的任何其他一次性模式同时提供时作为参数错误退出非 0；读写数据库失败时向标准错误输出可读错误并退出非 0 且不修改队列；帮助输出列出这两个选项。

#### Scenario: 搜索并打印匹配曲目

- **WHEN** 曲库包含艺术家 A 的曲目与艺术家 B 的曲目，用户运行 `music-tui --search "s:A"`
- **THEN** 标准输出按默认排序打印艺术家 A 的每首匹配曲目（艺术家、标题、路径以 TAB 分隔）
- **AND** 最后一行打印 `Matched N tracks`
- **AND** 退出码为 0 且不启动 TUI

#### Scenario: 无匹配

- **WHEN** 查询没有匹配任何曲目
- **THEN** 标准输出只打印 `Matched 0 tracks` 且退出 0

#### Scenario: 搜索并入队

- **WHEN** 用户运行 `music-tui --search-queue "t:night"` 且匹配两首曲目
- **THEN** 两首曲目 ID 按结果顺序追加到持久化队列末尾（已有项跳过）
- **AND** 标准输出打印 `Queued N tracks` 并退出 0

#### Scenario: 查询为空或选项冲突

- **WHEN** 用户提供空查询或同时提供 `--search` 与 `--list-playlists`（或 `--search-queue` 与 `--search`）
- **THEN** 标准错误输出参数错误并退出非 0

## ADDED Requirements

### Requirement: 搜索导出命令行

`--search <查询>` 与 `--export-out <路径>` 同时提供时，应用 SHALL 把匹配该查询的曲目按曲库默认排序写出为扩展 M3U 文件（`#EXTM3U` 头与每首的 `#EXTINF` 行，与歌单导出格式一致，原子写），向标准输出打印 `Exported N tracks to <路径>` 并退出 0；无匹配时 SHALL 写出仅含 `#EXTM3U` 头的文件并同样退出 0。写出失败时 SHALL 向标准错误输出可读错误并退出非 0。该模式 SHALL NOT 启动 TUI、初始化音频或修改曲库与歌单。`--export-out` 未配合 `--export-playlist` 或 `--search`、`--search` 与 `--search-queue` 或 `--export-playlist` 同时提供时 SHALL 作为参数错误退出非 0。

#### Scenario: 导出搜索结果

- **WHEN** 曲库含艺术家 A 与艺术家 B 的曲目，用户运行 `music-tui --search "s:A" --export-out /tmp/a.m3u`
- **THEN** `/tmp/a.m3u` 按曲库默认顺序写出艺术家 A 的匹配曲目
- **AND** 标准输出打印 `Exported N tracks to /tmp/a.m3u` 并退出 0

#### Scenario: 无匹配导出空歌单文件

- **WHEN** 查询没有任何匹配曲目且提供了 `--export-out`
- **THEN** 目标文件只含 `#EXTM3U` 头行且退出 0

#### Scenario: 缺少导出目标时仍为输出模式

- **WHEN** 用户只提供 `--search "s:A"` 而未提供 `--export-out`
- **THEN** 仍按打印匹配曲目与 `Matched N tracks` 的模式运行并退出 0
