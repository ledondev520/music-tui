## ADDED Requirements

### Requirement: 复制歌单

歌单列表层触发 `playlist.duplicate` SHALL 复制光标选中的歌单：新歌单名称由源名称追加本地化无关的 `(copy)` 后缀生成，若已存在同名歌单 SHALL 依次使用 `(copy 2)`、`(copy 3)` 等后缀直到不重名；新歌单 SHALL 包含源歌单中仍存在于曲库的全部曲目并保持原顺序与连续位置编号，新歌单创建后 SHALL 立即出现在歌单列表并持久化，光标 SHALL 定位到新副本，状态栏显示包含新名称的本地化成功提示。内置收藏歌单 SHALL 可被复制为普通歌单。空歌单列表或无有效光标时触发 SHALL 无操作。

#### Scenario: 复制歌单

- **WHEN** 歌单列表含歌单 Road（曲目 A、B、C），用户选中它触发 `playlist.duplicate`
- **THEN** 创建新歌单 Road (copy)，顺序包含 A、B、C
- **AND** 光标位于 Road (copy) 且状态栏显示复制成功提示

#### Scenario: 重名后缀

- **WHEN** 歌单列表中已存在 Road 与 Road (copy)，用户再次复制 Road
- **THEN** 新歌单命名为 Road (copy 2)

#### Scenario: 复制收藏歌单

- **WHEN** 用户选中内置收藏歌单触发 `playlist.duplicate`
- **THEN** 创建一个普通歌单副本，包含收藏歌单中的曲目
