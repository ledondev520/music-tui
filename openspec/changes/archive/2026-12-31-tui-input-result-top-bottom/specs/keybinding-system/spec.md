## ADDED Requirements

### Requirement: 输入框结果首尾跳转

键位注册表 SHALL 在输入作用域 `input.search` 与 `input.add_tracks` 把 `nav.top` 绑定到 `ctrl+g`、把 `nav.bottom` 绑定到 `ctrl+o`，且 SHALL NOT 占用文本输入框默认用于光标或删除编辑的组合键。在任一搜索输入框（曲库、歌单曲目、歌单列表、队列、最近播放、最常播放）或歌单添加曲目面板的结果非空时触发 `nav.top` / `nav.bottom` SHALL 把结果光标移到首行 / 末行并保持选中行可见（搜索框同步滚动文本）；结果为空时 SHALL 无操作。

#### Scenario: 搜索框跳到结果首尾

- **WHEN** 用户在曲库搜索框输入查询得到多行结果，触发 `nav.bottom` 后再触发 `nav.top`
- **THEN** 结果光标先移到末行、再回到首行
- **AND** 查询文本不被修改

#### Scenario: 浮层与歌单搜索框一致

- **WHEN** 用户在队列浮层、最近播放浮层或歌单列表搜索框中触发 `nav.top` / `nav.bottom`
- **THEN** 对应结果光标在过滤后的首行与末行之间跳转

#### Scenario: 添加曲目面板与空结果

- **WHEN** 用户在添加曲目面板触发 `nav.bottom`
- **THEN** 结果光标移到最后一个结果
- **WHEN** 搜索结果为空时触发 `nav.top` 或 `nav.bottom`
- **THEN** 光标保持不变且不报错
