## ADDED Requirements

### Requirement: 队列移动命令行

命令行 SHALL 支持 `--queue-move <路径>` 配合 `--to-index <n>`：打开本地数据库后把持久化队列中匹配该路径（清理后路径与曲库一致比较）的第一个条目移动到 0 起始的目标下标 `n`（越界时夹紧到 `[0, 队列长度-1]`）并保存，向标准输出打印 `Moved <标题> to position <n+1>`（位置 1 起始）后退出 0。`--to-index` 负值、缺少配对选项、路径为空白或与其他一次性模式同时提供时 SHALL 作为参数错误以退出码 2 退出；路径无法匹配曲库曲目或该曲目不在队列中时 SHALL 向标准错误输出可读错误并以 1 退出且不修改队列。该模式 SHALL NOT 启动 TUI、初始化音频或修改歌单与播放历史。

#### Scenario: 移动队首到队尾

- **WHEN** 持久化队列为 a、b、c（曲库含对应路径），用户运行 `music-tui --queue-move /m/a.mp3 --to-index 2`
- **THEN** 队列变为 b、c、a 并打印 `Moved Alpha to position 3` 并退出 0

#### Scenario: 越界夹紧

- **WHEN** 队列为 a、b、c，用户运行 `--queue-move /m/a.mp3 --to-index 99`
- **THEN** 队列变为 b、c、a 并打印 `Moved Alpha to position 3` 并退出 0

#### Scenario: 路径未入队与参数错误

- **WHEN** 路径匹配曲库但不在队列中，或路径不匹配任何曲库曲目
- **THEN** 标准错误输出可读错误并退出 1 且队列不变
- **WHEN** 用户传入 `--queue-move /m/a.mp3`（缺 `--to-index`）、`--to-index -1`、`--to-index 1`（缺 `--queue-move`），或与 `--clear-queue` 等其他模式组合
- **THEN** 以 2 退出并输出可读错误

### Requirement: 队列反转命令行

命令行 SHALL 支持 `--queue-reverse`：打开本地数据库后反转持久化队列顺序并保存，向标准输出打印 `Reversed N queued tracks`（N 为队列条目数）后退出 0；队列为空或仅有 1 项时队列不变但仍打印摘要。与其他一次性模式同时提供时 SHALL 以退出码 2 退出并输出可读错误；读写失败时输出可读错误并以 1 退出且不修改队列。该模式 SHALL NOT 启动 TUI、初始化音频或修改歌单与播放历史。

#### Scenario: 反转队列

- **WHEN** 持久化队列为 a、b、c，用户运行 `music-tui --queue-reverse`
- **THEN** 队列变为 c、b、a 并打印 `Reversed 3 queued tracks` 并退出 0

#### Scenario: 空队列与单条目队列

- **WHEN** 队列为空或仅有 1 项
- **THEN** 队列保持不变并分别打印 `Reversed 0 queued tracks` / `Reversed 1 queued tracks` 并退出 0

#### Scenario: 模式冲突

- **WHEN** 用户同时传入 `--queue-reverse` 与 `--queue-prune` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误
