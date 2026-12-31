## ADDED Requirements

### Requirement: 曲库同步命令行

命令行 SHALL 支持 `-sync` / `--sync`：应用 SHALL 在打开本地数据库后执行与 TUI 启动相同的增量曲库同步：同步目录取首个位置参数（提供时）否则取已保存的音乐目录，两者皆无时回退默认音乐目录并保存。同步完成后 SHALL 读取曲库总数并向标准输出打印 `Synced N tracks (A added, U updated, D removed)` 后退出 0；同步过程中遇到非致命解析错误 SHALL 继续扫描并在标准错误输出可读警告。音乐目录不存在、不是目录或读取数据库失败时 SHALL 向标准错误输出可读错误并退出非 0 且不删除任何曲目。该模式 SHALL NOT 启动 TUI 或初始化音频；与其它一次性模式同时提供时 SHALL 作为参数错误退出非 0。帮助输出 SHALL 列出该选项。

#### Scenario: 同步空目录并退出

- **WHEN** 音乐目录存在且为空，用户运行 `music-tui --sync <目录>`
- **THEN** 标准输出打印 `Synced 0 tracks (0 added, 0 updated, 0 removed)` 并退出 0
- **AND** 不启动 TUI

#### Scenario: 增量移除已删除文件

- **WHEN** 数据库中有曲目指向已从磁盘删除的文件，用户运行 `music-tui --sync <目录>`
- **THEN** 该曲目被移除且摘要中的 removed 计数为 1

#### Scenario: 音乐目录不存在

- **WHEN** 指定的音乐目录不存在或不是目录
- **THEN** 标准错误输出可读错误并退出非 0
- **AND** 曲库数据保持不变

#### Scenario: 与其他模式冲突

- **WHEN** 用户同时提供 `--sync` 与 `--list-playlists`
- **THEN** 输出参数错误并退出非 0
