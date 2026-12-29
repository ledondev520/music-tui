## ADDED Requirements

### Requirement: 歌单列表翻页

歌单列表层 SHALL 支持通过 `nav.page_down` / `nav.page_up`（`PgDn / Ctrl+D`、`PgUp / Ctrl+U`）按一个视口高度在歌单间移动光标，与曲目列表、分组视图和队列浮层保持一致；空歌单列表时动作 SHALL 无效果。

#### Scenario: 向下翻页

- **WHEN** 歌单列表有多于一个视口高度的歌单且光标位于首项，用户触发 `nav.page_down`
- **THEN** 光标下移一个视口高度的歌单行数
- **AND** 选中行滚动文本同步为新选中的歌单

#### Scenario: 边界夹紧

- **WHEN** 歌单数量不足一个视口高度，用户触发 `nav.page_down` 或再对首项触发 `nav.page_up`
- **THEN** 光标分别夹紧到最后一个或第一个歌单

#### Scenario: 空歌单列表

- **WHEN** 歌单列表为空时用户触发 `nav.page_down` 或 `nav.page_up`
- **THEN** 列表状态不变且不报错
