## MODIFIED Requirements

### Requirement: 全局重新扫描

触发 `global.reload` SHALL 在除搜索框与命名输入框外的任意 scope 立即触发对当前音乐目录的增量同步；设置编辑态 SHALL 先保存目录再触发；扫描进行中再次触发 SHALL 被忽略而不中断在途同步，并 SHALL 在状态栏显示扫描中反馈。该绑定 SHALL 来自键位注册表。

#### Scenario: 主视图重新扫描

- **WHEN** 用户在曲库或歌单主视图触发 `global.reload`
- **THEN** 开始同步并显示扫描状态
- **AND** 完成后报告当前曲目数量

#### Scenario: 浮层内重新扫描

- **WHEN** 用户在帮助、信息、队列或设置浮层触发 `global.reload`
- **THEN** 开始同步并显示扫描状态
- **AND** 浮层保持打开

#### Scenario: 设置编辑态重扫

- **WHEN** 用户在设置目录编辑态触发 `global.reload`
- **THEN** 目录先保存再开始同步

#### Scenario: 扫描中再次触发

- **WHEN** 同步正在进行时用户再次触发 `global.reload`
- **THEN** 不启动新的同步也不取消在途任务
- **AND** 状态栏显示扫描中反馈

#### Scenario: 搜索输入不重扫

- **WHEN** 搜索框或歌单命名框处于输入态且用户按下 `global.reload` 的绑定键
- **THEN** 不触发同步
- **AND** 按键不产生应用动作
