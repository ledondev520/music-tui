## MODIFIED Requirements

### Requirement: 列表导航效率

曲目列表、分组视图与歌单列表 SHALL 支持跳到正在播放曲目（歌单列表除外）、按视口翻页、跳到首尾；搜索结果列表与添加曲目结果列表 SHALL 支持按各自结果区域的可见行数翻页；这些动作 SHALL 由键位注册表解析。

#### Scenario: 跳到正在播放

- **WHEN** 当前有播放曲目且用户触发 `nav.jump_playing`
- **THEN** 光标定位到该曲目并进入可视区域

#### Scenario: 翻页

- **WHEN** 用户触发 `nav.page_down`
- **THEN** 光标下移一个视口高度且选中行保持可见

#### Scenario: 无播放曲目

- **WHEN** 没有正在播放的曲目且用户触发 `nav.jump_playing`
- **THEN** 状态不变并给出提示

#### Scenario: 分组视图翻页

- **WHEN** 用户在 Albums 或 Artists 分组视图触发 `nav.page_down` 或 `nav.page_up`
- **THEN** 分组光标按可见分组行数向下或向上移动
- **AND** 光标始终限制在有效分组范围内

#### Scenario: 歌单列表翻页

- **WHEN** 用户在歌单列表层触发 `nav.page_down` 或 `nav.page_up`
- **THEN** 歌单光标按可见歌单行数向下或向上移动
- **AND** 光标始终限制在有效歌单范围内且选中行滚动文本同步更新

#### Scenario: 搜索结果翻页

- **WHEN** 搜索结果超过一个视口高度且用户在搜索输入框触发 `nav.page_down` 或 `nav.page_up`
- **THEN** 结果光标按搜索结果区域可见行数（面板内高扣除搜索输入行、footer 与分割线）向下或向上移动
- **AND** 光标始终限制在结果范围内且选中行滚动文本同步更新

#### Scenario: 添加曲目结果翻页

- **WHEN** 添加曲目面板结果超过一个视口高度且用户触发 `nav.page_down` 或 `nav.page_up`
- **THEN** 结果光标按添加面板结果区域可见行数（面板内高扣除固定头 5 行）向下或向上移动
- **AND** 光标始终限制在结果范围内
