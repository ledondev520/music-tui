## MODIFIED Requirements

### Requirement: 无明显色终端保持纯文本输出

当终端颜色配置为无色（Ascii profile）时，所有界面面板、渐变文本、歌词渐变分隔线、封面艺术与歌单列表层 SHALL 输出纯文本而 SHALL NOT 发射任何 ANSI SGR 颜色转义序列；面板内容 SHALL 仍符合面板边框的直接路径要求，且封面艺术的半块字符布局与宽度 SHALL 与彩色配置一致。

#### Scenario: 无色终端歌单列表

- **WHEN** 颜色配置为无色且用户打开歌单列表层
- **THEN** 渲染结果不包含任何 SGR 颜色转义序列
- **AND** 面板内容通过 `panelBorderFits` 校验

#### Scenario: 彩色终端行为不变

- **WHEN** 颜色配置为 TrueColor、ANSI256 或 ANSI 且用户打开歌单列表层
- **THEN** 渲染结果与修改前逐字节一致

#### Scenario: 无色终端渐变与封面

- **WHEN** 颜色配置为无色并渲染渐变文本、歌词渐变分隔线或封面艺术
- **THEN** 输出不包含任何 SGR 颜色转义序列
- **AND** 渐变文本保持原文，封面艺术保持原有行数与列宽
