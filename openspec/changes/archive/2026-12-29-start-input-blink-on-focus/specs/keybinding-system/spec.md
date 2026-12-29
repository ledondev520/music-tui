## ADDED Requirements

### Requirement: 输入框聚焦启动光标闪烁

触发 `library.search`、设置面板文本字段进入编辑态、歌单新建/重命名、浮层新建歌单与添加曲目面板时，程序 SHALL 返回聚焦输入框产生的光标闪烁命令，使输入框聚焦后光标立即开始闪烁，SHALL NOT 丢弃该命令或重复投放初始闪烁消息。

#### Scenario: 搜索框聚焦开始闪烁

- **WHEN** 用户触发 `library.search`
- **THEN** 返回的 tea.Cmd 非空
- **AND** 执行后产生光标闪烁消息

#### Scenario: 设置编辑态聚焦开始闪烁

- **WHEN** 用户在设置面板对音乐目录或 p2chip 选项字段触发编辑
- **THEN** 返回的 tea.Cmd 非空
- **AND** 执行后产生光标闪烁消息
