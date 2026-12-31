## ADDED Requirements

### Requirement: 队头入队命令行

命令行 SHALL 支持可重复的 `--queue-next <路径>` 与 `--import-queue-next <路径>`：前者把路径匹配的曲库曲目按参数顺序、后者把 M3U 文件中匹配的曲目按文件顺序（未知路径静默跳过）插入持久化队列头部，跳过已在队列中的曲目 ID，原队列条目保持原顺序紧随其后，打印 `Queued N tracks` 并以 0 退出；`--dry-run` 打印 `Would queue N tracks` 且不写入。`--queue-next` 的无效路径使整条命令以 1 退出且不写入；两模式与其他一次性模式及彼此互斥（退出 2）。

#### Scenario: 插入队头

- **WHEN** 持久化队列为 c（曲库含 a、b、c），用户运行 `music-tui --queue-next /m/a.mp3 --queue-next /m/b.mp3`
- **THEN** 队列变为 a、b、c 并打印 `Queued 2 tracks` 且退出 0

#### Scenario: 跳过已排队曲目

- **WHEN** 队列为 a、c 且用户运行 `--queue-next /m/a.mp3 --queue-next /m/b.mp3`
- **THEN** 队列变为 b、a、c 并打印 `Queued 1 tracks` 且退出 0

#### Scenario: M3U 导入队头与干跑

- **WHEN** M3U 含 `/m/b.mp3` 与未知路径，用户运行 `--import-queue-next q.m3u --dry-run`
- **THEN** 打印 `Would queue 1 tracks` 且队列不变

#### Scenario: 参数错误

- **WHEN** 用户传入 `--queue-next ""`、未知路径，或把 `--queue-next` 与 `--stats` / `--import-queue-next` 同用
- **THEN** 以退出码 2（参数错误）或 1（未知路径）退出并输出可读错误且队列不变
