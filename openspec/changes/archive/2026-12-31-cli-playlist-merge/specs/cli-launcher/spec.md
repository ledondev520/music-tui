## ADDED Requirements

### Requirement: 歌单合并命令行

命令行 SHALL 支持 `-merge-playlist <源名称>` / `--merge-playlist <源名称>` 配合 `-into-playlist <目标名称>` / `--into-playlist <目标名称>`：打开本地数据库后按名称查找歌单（`favorites` 对应内置收藏歌单），把源歌单中仍存在于曲库的曲目按源歌单顺序追加到目标歌单末尾，已在目标歌单中的曲目跳过，向标准输出打印 `Merged N tracks into <目标名称>` 后退出 0（空源歌单打印 `Merged 0 tracks into <目标名称>`）；目标歌单不存在时 SHALL 以目标名称为基础创建新歌单（重名追加数字后缀）并写入全部源曲目。两个选项必须成对出现，任一为空白、源与目标名称相同（不区分大小写）、或与其它一次性模式同时提供时 SHALL 作为参数错误退出非 0；源歌单不存在或读写数据库失败时 SHALL 输出可读错误并退出非 0 且不修改任何歌单。该模式 SHALL NOT 启动 TUI、初始化音频或修改队列与播放状态。

#### Scenario: 合并到已有歌单

- **WHEN** 源歌单 A 含曲目 x、y、z，目标歌单 B 含 y，用户运行 `music-tui --merge-playlist A --into-playlist B`
- **THEN** B 末尾追加 x、z（保留原有顺序，y 去重跳过），标准输出打印 `Merged 2 tracks into B` 并退出 0

#### Scenario: 目标歌单不存在时创建

- **WHEN** 目标歌单 C 不存在且源歌单 A 含 3 首曲目，用户运行 `--merge-playlist A --into-playlist C`
- **THEN** 创建歌单 C 并写入 3 首曲目，打印 `Merged 3 tracks into C` 并退出 0

#### Scenario: 合并到收藏歌单

- **WHEN** 用户运行 `--merge-playlist A --into-playlist favorites`
- **THEN** 源歌单曲目追加到内置收藏歌单并打印合并数量

#### Scenario: 参数错误与源不存在

- **WHEN** 用户只提供 `--merge-playlist A` 而无 `--into-playlist`，或源与目标相同，或源歌单不存在
- **THEN** 输出可读错误并退出非 0，且不修改任何歌单
