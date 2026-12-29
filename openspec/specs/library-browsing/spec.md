# library-browsing Specification

## Purpose
定义本地曲库的浏览层级、搜索语义、列表导航与渲染约束，使用户能在大型曲库中快速定位并开始播放。搜索始终作用于曲目，分组视图只改变浏览维度。

## Requirements

### Requirement: 曲库浏览层级

本地曲库 SHALL 提供 Tracks、Albums、Artists 三种浏览层级，并允许在层级间下钻与返回；触发 `library.view_tracks`、`library.view_albums`、`library.view_artists` SHALL 分别直达对应层级。

#### Scenario: 从专辑进入曲目

- **WHEN** 用户在 Albums 层级选中专辑并触发 `library.drill_down`
- **THEN** 显示该专辑的曲目，按曲目编号排序
- **AND** 触发 `library.back` 返回 Albums 并保持原光标位置

#### Scenario: 切换浏览层级

- **WHEN** 用户在曲库视图触发 `library.view_albums`
- **THEN** 列表按 Albums 重建，光标置于首项

#### Scenario: 旧循环键无绑定

- **WHEN** 用户在曲库视图按 `v`
- **THEN** 浏览层级不变
- **AND** `v` 不出现在任何键位提示中

### Requirement: 搜索语义统一

搜索 SHALL 大小写不敏感，默认匹配标题、艺术家、专辑；SHALL 支持 `s:`、`a:`、`t:`、`f:` 前缀限定字段；本地库与“添加到歌单”面板 SHALL 使用相同语义。

#### Scenario: 默认搜索

- **WHEN** 用户输入 `blue`
- **THEN** 标题、艺术家或专辑包含 `blue` 的曲目都会出现

#### Scenario: 前缀搜索

- **WHEN** 用户输入 `a:kind`
- **THEN** 仅专辑名包含 `kind` 的曲目出现

#### Scenario: 添加面板同语义

- **WHEN** 用户在添加曲目面板输入相同查询
- **THEN** 结果集合与本地库搜索一致

### Requirement: 过滤状态可见

搜索输入关闭后，生效的过滤条件 SHALL 在列表头部显示查询词与清除提示，直到被清除；清除提示 SHALL 由键位注册表生成。

#### Scenario: 播放后保留过滤

- **WHEN** 用户在搜索结果中触发 `playback.play` 并关闭输入框
- **THEN** 列表仍只显示匹配结果
- **AND** 头部显示查询词与 `library.clear_filter` 的键位提示

#### Scenario: 清除过滤

- **WHEN** 用户触发 `library.clear_filter`
- **THEN** 过滤清除并恢复完整列表
- **AND** 光标回到正在播放曲目（若存在）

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

### Requirement: 渲染不查询数据库

列表与浮层的单帧渲染 SHALL NOT 发起数据库查询；所有计数与元数据 SHALL 在消息处理阶段预先加载。

#### Scenario: 浏览歌单列表

- **WHEN** 用户在歌单列表连续移动光标
- **THEN** 渲染过程不产生数据库查询
- **AND** 每行计数保持正确

### Requirement: 空结果提示

搜索无结果时 SHALL 显示包含当前查询词的空状态和清除提示；清除提示 SHALL 由键位注册表生成。

#### Scenario: 无匹配

- **WHEN** 查询无匹配曲目
- **THEN** 面板显示无匹配结果及查询词
- **AND** 提示 `library.clear_filter` 的绑定键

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

### Requirement: 分组视图发起搜索并恢复视图

在 Albums / Artists 分组视图或下钻曲目列表触发 `library.search` 时，程序 SHALL 立即切换到平铺曲目结果视图并显示搜索输入行与输入态 footer，同时记住当前分组视图（或下钻上下文）；输入查询时展示搜索过滤结果；搜索取消（`library.search_cancel`）或过滤清除后，SHALL 恢复搜索前的视图：下钻态恢复原下钻的曲目列表，非下钻态恢复搜索前的分组视图并保留搜索前的分组光标位置，SHALL NOT 将分组光标重置为首项。

#### Scenario: 分组视图搜索后取消

- **WHEN** 用户在 Albums 视图按 `/` 输入查询后按 `Esc` 取消搜索
- **THEN** 搜索期间列表以平铺曲目视图显示过滤结果
- **AND** 取消搜索后恢复 Albums 视图与完整曲目列表

#### Scenario: 取消搜索保留分组光标

- **WHEN** 用户在 Albums 或 Artists 视图选中第 2 个分组后按 `/` 搜索，随后按 `Esc` 取消搜索
- **THEN** 恢复分组视图
- **AND** 分组光标仍位于第 2 个分组

#### Scenario: 分组视图打开搜索立即显示输入行

- **WHEN** 用户在 Albums 或 Artists 分组视图按 `/` 打开搜索
- **THEN** 画面立即切换为平铺曲目视图并渲染搜索输入行与输入态 footer
- **AND** 此时按 `Esc` 取消（未输入任何字符）后恢复原分组视图与光标

#### Scenario: 下钻后搜索取消恢复下钻

- **WHEN** 用户从 Albums 视图下钻进入某专辑曲目列表后按 `/` 搜索，随后按 `Esc` 取消搜索
- **THEN** 搜索期间列表展示全库搜索过滤结果
- **AND** 取消搜索后恢复该专辑的下钻曲目列表而不是全库或分组列表

### Requirement: 添加曲目面板非查询按键保持结果光标

歌单内联「添加曲目」面板中，在搜索输入框内触发不改变查询文本的按键（如左右方向键、Home/End、Ctrl+A/E 等光标移动键）时，结果列表光标 `addCursor` SHALL 保持不变；仅当查询文本实际改变或结果集变化导致越界时才调整光标。

#### Scenario: 移动输入光标不重置结果选中项

- **WHEN** 添加曲目面板的结果光标位于第 2 项，用户在输入框按左方向键或 Ctrl+A
- **THEN** 结果光标仍停留在第 2 项
- **AND** 结果列表保持不变

#### Scenario: 输入查询字符回到首项

- **WHEN** 添加曲目面板的结果光标位于非首项，用户输入一个查询字符使查询变化
- **THEN** 结果光标重置到首项

### Requirement: 曲目列表右侧格式时长列按内容宽度排版

曲目列表、歌单曲目列表与添加曲目面板的右侧格式与时长列 SHALL 按当前曲库中实际最宽的「格式 时长」文本宽度（至少 10 列）排版；每行可见宽度 SHALL 等于面板内宽，含超长时长（如 100 分钟以上）的曲目不溢出、不错位；面板宽度不足时 SHALL 保证中间列至少 4 列。

#### Scenario: 超长时长曲目行宽

- **WHEN** 曲库包含一首时长超过 100 分钟（格式化为 `100:05`）的 FLAC 曲目并渲染曲目列表
- **THEN** 右侧格式时长列按实际宽度展开
- **AND** 该行可见宽度等于面板内宽且不溢出

### Requirement: 分组视图右侧计数列按内容宽度排版

Albums 与 Artists 分组列表的右侧曲目计数列 SHALL 按当前分组中最宽的本地化计数文本宽度（至少 10 列）排版；每行可见宽度 SHALL 等于面板内宽，大分组计数（如 100000 首的 `100000 tracks`）不换行、不错位；面板宽度不足时 SHALL 保证中间列至少 4 列。

#### Scenario: 大分组计数行不换行

- **WHEN** 用户处于 Albums 或 Artists 分组视图，某个分组包含 100000 首曲目且渲染分组列表
- **THEN** 右侧计数列按实际计数文本宽度展开
- **AND** 每行可见宽度等于面板内宽且计数文本不换行到下一行

### Requirement: 搜索过滤后光标保持

搜索过滤生效期间，非查询变化的过滤条件更新（如切换格式偏好、播放搜索结果关闭输入框）SHALL NOT 将结果光标重置到首项；仅当用户输入导致查询文本实际变化时，光标 SHALL 跳到首项（或由越界夹紧）。

#### Scenario: 播放搜索结果后切换格式偏好

- **WHEN** 用户在搜索结果中选中第 2 行并触发 `library.search_play` 关闭输入框，随后在设置面板切换格式偏好
- **THEN** 结果列表光标仍保持在原选中行（若仍存在）
- **AND** 不因 `lastQuery` 失配而跳回首项

### Requirement: 内联输入框长查询横向滚动

曲库搜索输入、歌单「添加曲目」搜索输入与歌单新建/重命名输入在内容宽度超过当前面板可用宽度时 SHALL 横向滚动显示光标附近的内容，保证光标与正在输入的尾部字符可见；渲染行宽度 SHALL NOT 超过面板内宽。

#### Scenario: 长搜索查询保持光标可见

- **WHEN** 用户在曲库搜索框输入长度超过面板内宽的查询
- **THEN** 搜索输入行横向滚动到光标位置
- **AND** 输入行可见宽度不超过面板内宽且可见正在输入的尾部字符
