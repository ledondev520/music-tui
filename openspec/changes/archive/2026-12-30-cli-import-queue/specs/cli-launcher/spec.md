## ADDED Requirements

### Requirement: 队列导入命令行

命令行 SHALL 支持 `-import-queue <m3u 路径>` / `--import-queue <m3u 路径>`：应用 SHALL 在打开本地数据库后解析该 M3U 文件（相对路径条目按文件所在目录解析，重复路径去重），把能匹配到现有曲库曲目（清理后的路径一致比较）的曲目 ID 按 M3U 顺序追加到持久化播放队列末尾，已存在于队列的 ID SHALL 跳过且不改动其原有顺序；向标准输出打印 `Queued N tracks` 后退出 0。未匹配到任何曲库曲目的路径 SHALL 静默跳过；文件不存在或解析失败时 SHALL 向标准错误输出可读错误并退出非 0 且 SHALL NOT 修改持久化队列。路径缺失或为空白、与其它一次性模式同时提供时 SHALL 作为参数错误退出非 0。该模式 SHALL NOT 启动 TUI、初始化音频或修改会话中最后播放曲目。帮助输出 SHALL 列出该选项。

#### Scenario: 从 M3U 恢复队列

- **WHEN** 曲库包含 `/m/a.mp3` 与 `/m/b.mp3`，用户导出队列后清空队列，再运行 `music-tui --import-queue /tmp/q.m3u`
- **THEN** 持久化队列按 M3U 中的路径顺序重新追加匹配曲目
- **AND** 标准输出打印 `Queued 2 tracks` 并退出 0

#### Scenario: 跳过已在队列与未知路径

- **WHEN** 队列已含 `/m/a.mp3` 且 M3U 还列出 `/m/missing.mp3` 与 `/m/b.mp3`
- **THEN** 只追加 `/m/b.mp3`，未知路径被跳过且计数为 1

#### Scenario: 文件不存在或缺少路径

- **WHEN** 用户提供不存在的 M3U 路径，或只提供 `--import-queue` 而不带路径
- **THEN** 标准错误输出可读错误或参数错误并退出非 0
- **AND** 持久化队列保持不变
