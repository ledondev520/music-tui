## ADDED Requirements

### Requirement: 歌单导入命令行

命令行 SHALL 支持 `-import-playlist <m3u 路径>` / `--import-playlist <m3u 路径>` 与可选的 `-import-name <名称>` / `--import-name <名称>`：提供 M3U 路径时，应用 SHALL 在打开本地数据库后解析该文件、按曲库匹配曲目并创建新歌单（未指定名称时 SHALL 使用 M3U 文件基名去掉扩展名作为名称，同名歌单自动追加数字后缀），向标准输出打印包含命中曲目数与歌单名的摘要后退出 0；文件不存在、无法解析或缺失必要参数时 SHALL 向标准错误输出可读错误并退出非 0。该模式 SHALL NOT 启动 TUI、初始化音频或加载会话；仅提供 `-import-name` 而无 `-import-playlist` SHALL 作为参数错误退出非 0。帮助输出 SHALL 列出这两个选项。

#### Scenario: 导入并退出

- **WHEN** 用户运行 `music-tui --import-playlist /tmp/mix.m3u`
- **THEN** 创建名为 `mix` 的歌单并写入匹配曲目
- **AND** 标准输出打印摘要并退出 0
- **AND** 不启动 TUI

#### Scenario: 自定义名称

- **WHEN** 用户提供 `--import-name Road`
- **THEN** 新歌单使用名称 `Road`（重名时追加数字后缀）

#### Scenario: 文件不存在

- **WHEN** 用户提供不存在的 M3U 路径
- **THEN** 标准错误输出可读错误并退出非 0

#### Scenario: 缺少导入路径

- **WHEN** 用户只提供 `--import-name X`
- **THEN** 输出参数错误并退出非 0
