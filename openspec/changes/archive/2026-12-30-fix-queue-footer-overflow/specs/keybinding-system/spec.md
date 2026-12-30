## MODIFIED Requirements

### Requirement: 四层键位提示

状态栏 SHALL 最多显示 6 个 chip，按 `?`、主操作、导航、播放、上下文动作、退出六槽固定排列；窄终端 SHALL 按上下文动作、播放、导航的顺序丢弃，`?`、主操作与退出 SHALL 始终保留。浮层 footer SHALL 显示 2-4 个 chip 且 `Esc` 永远最后；队列浮层非空时 footer SHALL 依次为播放选中、移动、移除与关闭（单项队列省略移动，空队列仅关闭）。帮助浮层 SHALL 分五区，当前上下文区置首。README SHALL 由注册表生成。

#### Scenario: 窄终端丢弃顺序

- **WHEN** 终端宽度不足以显示全部 6 个 chip
- **THEN** 先丢弃上下文动作 chip，再丢弃播放 chip，最后丢弃导航 chip
- **AND** `?`、主操作与退出 chip 保持可见

#### Scenario: 队列浮层 footer 槽位

- **WHEN** 队列浮层打开且队列至少有 2 项
- **THEN** footer 最多显示 4 个 chip：播放选中、移动、移除与关闭
- **AND** 关闭（Esc）位于最后

#### Scenario: 页面不显示未绑定键

- **WHEN** 用户在歌单列表层查看状态栏
- **THEN** 状态栏只显示该页面 scope 栈中可解析的键
- **AND** 不显示当前页面未绑定的键

#### Scenario: 帮助浮层分区展示

- **WHEN** 用户在歌单列表层打开帮助浮层
- **THEN** 当前上下文区只显示该页面的绑定
- **AND** 全局、曲库、歌单、媒体键分区分别展示各自 scope 的绑定

#### Scenario: 帮助浮层分区

- **WHEN** 用户打开帮助浮层
- **THEN** 五个分区按当前上下文、全局、曲库、歌单、媒体键排列
- **AND** 当前上下文区显示当前 scope 的全部绑定

#### Scenario: README 生成块一致

- **WHEN** 运行键位文档生成命令
- **THEN** README 生成块与注册表内容一致
- **AND** 生成块之外的段落不残留旧键
