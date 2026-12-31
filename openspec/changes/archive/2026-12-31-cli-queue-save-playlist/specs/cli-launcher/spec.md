## ADDED Requirements

### Requirement: 队列保存为歌单命令行

命令行 SHALL 支持 `--save-queue-playlist <名称>`：打开本地数据库后读取持久化播放队列，按队列顺序把仍存在于曲库的曲目保存为名为 `<名称>` 的新歌单（缺失曲目跳过，重名自动追加 ` (2)`、` (3)` 等后缀），并打印 `Saved N tracks to <实际歌单名>`；队列为空时仍创建空歌单并打印 `Saved 0 tracks to …`，且不改动队列本身。名称为空或与其他一次性模式同时提供 SHALL 以退出码 2 退出并输出可读错误。

#### Scenario: 保存队列为新歌单

- **WHEN** 持久化队列为 a、ghost、b（ghost 不在曲库）且用户运行 `--save-queue-playlist Road`（Road 不存在）
- **THEN** 创建名为 Road 的歌单依次包含 a、b 并输出 `Saved 2 tracks to Road`
- **AND** 持久化队列保持 a、ghost、b 不变

#### Scenario: 重名追加后缀

- **WHEN** 已存在名为 Road 的歌单且用户再次运行 `--save-queue-playlist Road`
- **THEN** 新歌单命名为 `Road (2)` 并输出 `Saved N tracks to Road (2)`

#### Scenario: 空队列

- **WHEN** 持久化队列为空且用户运行 `--save-queue-playlist Empty`
- **THEN** 创建空歌单并输出 `Saved 0 tracks to Empty`

#### Scenario: 参数错误

- **WHEN** 名称为空或同时传入其他一次性模式
- **THEN** 以 2 退出并输出可读错误
