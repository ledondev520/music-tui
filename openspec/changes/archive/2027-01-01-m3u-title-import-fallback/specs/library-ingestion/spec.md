## ADDED Requirements

### Requirement: M3U 标题回退导入

解析 M3U 时 SHALL 优先使用非注释路径行（忽略空行与 `#` 开头行，去重并按文件所在目录解析相对路径）；以 `file://` 开头的路径行 SHALL 解码为本地路径。解析结果没有任何路径行但存在 `#EXTINF:<秒数>,<标题>` 行时，导入 SHALL 回退为按标题匹配曲库：标题（去空白、大小写不敏感）与曲目的 `艺术家 - 标题` 或显示标题精确相等即命中，多首命中取曲库顺序第一首。未命中的标题 SHALL NOT 中断导入，命令行 SHALL 在 stderr 输出 `music-tui: <文件>: no track matches "<标题>"` 警告并继续导入其余条目。存在至少一条路径行时 SHALL 仅按路径匹配，不混用标题回退。

#### Scenario: 仅含 #EXTINF 的 M3U 按标题导入

- **WHEN** 用户导入一份只包含 `#EXTM3U` 与若干 `#EXTINF:<秒数>,<艺术家> - <标题>` 行的 M3U 文件
- **THEN** 曲库中艺术家与标题精确匹配（大小写不敏感）的曲目被导入并按文件顺序排列
- **AND** 只写标题不写艺术家时标题与曲目显示标题精确匹配同样命中

#### Scenario: 未匹配标题警告

- **WHEN** 仅含 `#EXTINF` 的 M3U 中有标题在曲库中不存在
- **THEN** 命令行在 stderr 打印对应的 `no track matches` 警告
- **AND** 其余匹配标题照常导入

#### Scenario: file URI 路径行

- **WHEN** M3U 的路径行写成 `file:///music/a%20b.mp3`
- **THEN** 解析为本地路径 `/music/a b.mp3` 并参与按路径匹配

#### Scenario: 存在路径行时不回退标题

- **WHEN** M3U 同时包含路径行与 `#EXTINF` 标题行
- **THEN** 仅按路径行匹配曲库，不追加按标题匹配的曲目
