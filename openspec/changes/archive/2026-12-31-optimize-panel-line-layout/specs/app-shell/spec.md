## ADDED Requirements

### Requirement: 面板边框直连渲染逐字节等价

曲目列表面板与右侧播放器面板的直连边框渲染 SHALL 与逐行居中/内边距加 lipgloss 样式回退路径逐字节等价：在 TrueColor、Ascii 与量化色彩 profile 下，含 CJK、emoji、SGR 样式、制表符、回车、超宽行与超多行内容时输出一致；满足直连条件的内容 SHALL 在一次测量中得到每行宽度与行边界并据此写行，不满足条件时 SHALL 回退到既有 lipgloss 渲染路径。

#### Scenario: 直连路径与旧实现一致

- **WHEN** 对同一批多行内容（含中文、SGR 序列、tab、回车、超宽行）分别调用直连边框渲染与既有居中+面板回退渲染
- **THEN** 两种路径输出逐字节相同，且超宽或含控制字符的内容走回退路径

#### Scenario: 布局无效时回退

- **WHEN** 内容行宽超过内宽或在行尾留下未重置的 SGR 样式
- **THEN** 布局判定为无效并返回回退标记，调用方使用 lipgloss 样式渲染得到相同结果
