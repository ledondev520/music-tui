## ADDED Requirements

### Requirement: 分组视图图标列按图标集宽度排版

Albums 与 Artists 分组列表左侧图标列 SHALL 按当前图标集下专辑/艺术家图标的实际显示宽度加上 1 列分隔空格计算；中间列可用宽度 SHALL 扣除该图标列宽与右侧计数列宽；每行渲染宽度 SHALL 等于面板内宽，三种图标集（Nerd Font / Emoji / Plain）下均不溢出、不错位。

#### Scenario: Emoji 图标集宽图标

- **WHEN** 图标集为 Emoji 且用户在 Albums 或 Artists 分组视图渲染分组列表
- **THEN** 左侧图标按实际显示宽度占位
- **AND** 每行可见宽度等于面板内宽，右侧计数列与选中行背景对齐

#### Scenario: Nerd Font 与 Plain 图标集不变

- **WHEN** 图标集为 Nerd Font 或 Plain 时渲染分组列表
- **THEN** 图标列宽与中间列宽度与既有排版一致
- **AND** 每行可见宽度等于面板内宽
