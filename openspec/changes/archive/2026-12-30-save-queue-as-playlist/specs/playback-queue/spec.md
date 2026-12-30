## ADDED Requirements

### Requirement: 队列保存为歌单

队列浮层触发 `queue.save_playlist` SHALL 把当前队列的全部真实曲目（过滤生效时也保存完整队列而非过滤子集）按队列顺序保存为一个新歌单：歌单名称使用本地化的默认队列名称（如 `Queue` / `队列`），若已存在同名歌单 SHALL 依次追加 ` (2)`、` (3)` 等数字后缀直到不重名；仅保存仍存在于曲库的曲目并保持原顺序，缺失曲目跳过。保存成功后状态栏 SHALL 显示包含曲目数与歌单名的本地化瞬态提示（2 秒自动清除），保存失败时显示本地化错误提示；保存 SHALL NOT 修改队列内容、队列过滤、光标或关闭浮层。队列为空时触发 SHALL 不创建歌单并提示队列为空状态信息。

#### Scenario: 保存队列为歌单

- **WHEN** 队列包含曲目 A、B、C，用户在队列浮层触发 `queue.save_playlist`
- **THEN** 创建名为 `Queue` 的新歌单，顺序包含 A、B、C
- **AND** 状态栏显示包含 3 与歌单名的成功提示
- **AND** 队列与浮层保持不变

#### Scenario: 重名后缀

- **WHEN** 歌单列表已存在 `Queue`，用户再次触发 `queue.save_playlist`
- **THEN** 新歌单命名为 `Queue (2)`

#### Scenario: 过滤态保存完整队列

- **WHEN** 队列过滤生效且只显示部分行，用户触发 `queue.save_playlist`
- **THEN** 新歌单包含完整队列的全部曲目并保持原顺序

#### Scenario: 空队列

- **WHEN** 队列为空时用户在队列浮层触发 `queue.save_playlist`
- **THEN** 不创建歌单并提示队列为空
