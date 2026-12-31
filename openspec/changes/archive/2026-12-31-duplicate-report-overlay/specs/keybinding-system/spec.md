## ADDED Requirements

### Requirement: 重复曲目报告浮层

键位注册表 SHALL 在全局作用域把 `library.duplicate_report` 绑定到 `7`；按下后在任意主视图 SHALL 打开重复曲目报告浮层，列出按重复判定身份（艺术家 / 专辑 / 标题）分组且成员数不少于 2 的曲目组，每组显示编号、艺术家、专辑、标题、成员数与最佳格式。浮层 SHALL 支持 `j`/`k`/`g`/`G`/PageUp/PageDown 与 `/` 过滤导航、`Enter` 播放所选组的最佳成员、`e` 把所选组成员加入队尾、`E` 加入下一首、`Esc` 关闭（过滤生效时先清除过滤）。无重复时显示本地化空提示；帮助浮层与 README 生成键位表 SHALL 列出该绑定。

#### Scenario: 打开重复报告

- **WHEN** 曲库含同一首歌的 MP3 与 FLAC 两个版本，用户在曲目列表按 `7`
- **THEN** 解析为 `library.duplicate_report` 并打开重复报告浮层，显示 1 个组、成员数 2 与最佳格式 `FLAC`

#### Scenario: 浮层内操作与关闭

- **WHEN** 重复报告浮层打开且选中第一组，用户按 `e`
- **THEN** 该组全部成员按库顺序加入播放队列
- **AND** 按 `Esc` 后浮层关闭且回到原视图
