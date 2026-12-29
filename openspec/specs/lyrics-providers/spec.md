# lyrics-providers Specification

## Purpose

定义歌词内容的获取、缓存与显示行为：按本地文件优先、在线缓存兜底的顺序取得同步或纯文本歌词，网络失败时降级，供播放器面板与全屏歌词视图展示。

## Requirements

### Requirement: 歌词来源优先级

加载当前曲目歌词时，系统 SHALL 依次尝试本地 `.lrc` 文件与内嵌歌词，再尝试在线歌词来源；某个来源返回错误或空结果时 SHALL 继续尝试下一个来源。

#### Scenario: 本地歌词优先

- **WHEN** 曲目旁存在同名的 `.lrc` 文件
- **THEN** 使用本地歌词
- **AND** 不请求在线来源

#### Scenario: 在线来源兜底

- **WHEN** 本地没有歌词文件且在线来源返回歌词
- **THEN** 显示在线来源提供的歌词

#### Scenario: 无可用歌词

- **WHEN** 所有来源均无匹配歌词
- **THEN** 歌词视图显示无歌词状态
- **AND** 不影响播放

### Requirement: 在线歌词查询与降级

在线来源 SHALL 先按精确元数据（标题、艺术家、专辑、时长）查询；无可用歌词时 SHALL 以艺术家与标题进行搜索并选取最佳匹配；同步歌词 SHALL 优先于纯文本歌词。网络请求 SHALL 设置超时，失败 SHALL 视为无歌词并降级。

#### Scenario: 精确匹配命中

- **WHEN** 在线来源按元数据返回同步歌词
- **THEN** 使用该同步歌词
- **AND** 显示逐行时间轴

#### Scenario: 搜索回退

- **WHEN** 精确匹配没有返回可用歌词
- **THEN** 发起搜索并以最佳匹配结果作为歌词

#### Scenario: 请求超时

- **WHEN** 在线请求超时或网络不可用
- **THEN** 不阻塞界面
- **AND** 使用其余来源或显示无歌词状态

#### Scenario: 切歌取消旧请求

- **WHEN** 当前曲目的在线歌词尚未返回时切换到另一首曲目
- **THEN** 上一请求被取消
- **AND** 旧响应不会覆盖新曲目的歌词

### Requirement: 在线歌词缓存

在线查询结果 SHALL 缓存到本地缓存目录；缓存有效期 SHALL 为 30 天；空结果同样 SHALL 被缓存以避免重复查询；有效期内再次播放同一曲目 SHALL 直接使用缓存。

#### Scenario: 缓存命中

- **WHEN** 同一曲目在缓存有效期内再次加载歌词
- **THEN** 直接读取缓存结果
- **AND** 不发起网络请求

#### Scenario: 缓存过期

- **WHEN** 缓存记录超过有效期
- **THEN** 缓存失效并重新查询在线来源

### Requirement: 歌词格式解析

带时间戳的歌词 SHALL 解析为按时间排序的同步行；无有效时间戳的歌词 SHALL 作为纯文本静态行展示；空行 SHALL 被丢弃。

#### Scenario: 同步歌词解析

- **WHEN** 歌词文件包含多个带时间戳的行且顺序打乱
- **THEN** 按时间升序排列后展示

#### Scenario: 纯文本歌词

- **WHEN** 歌词内容没有任何有效时间戳
- **THEN** 所有行以静态方式显示
- **AND** 不进行当前行高亮

#### Scenario: UTF-8 BOM 文件

- **WHEN** LRC 或 SRT 歌词文件以 UTF-8 BOM 开头
- **THEN** 解析器忽略 BOM 并正常解析首行/首块时间戳与文本

### Requirement: 歌词显示与滚动

播放器歌词面板 SHALL 按当前播放位置高亮当前行并滚动使其可见；全屏歌词视图 SHALL 支持手动浏览执行 `lyrics.browse_up` / `lyrics.browse_down`，手动浏览 SHALL 在数秒内自动恢复跟随播放；触发 `lyrics.seek_line` SHALL 跳转到选中歌词行对应的播放时间。

#### Scenario: 跟随播放高亮

- **WHEN** 播放位置进入某歌词行时间范围
- **THEN** 该行高亮并保持可见

#### Scenario: 手动浏览后恢复

- **WHEN** 用户触发 `lyrics.browse_up` 后不再操作
- **THEN** 约 5 秒后恢复跟随播放位置

#### Scenario: 点击歌词定位

- **WHEN** 用户在浏览态选中某行并触发 `lyrics.seek_line`
- **THEN** 播放位置跳到该行时间并经偏移校正

#### Scenario: 歌词加载中

- **WHEN** 歌词仍在异步加载
- **THEN** 歌词视图显示加载提示
- **AND** 界面保持可操作

### Requirement: 在线请求标识

发往在线歌词来源的 HTTP 请求 SHALL 携带能标识本应用的 User-Agent，包含项目名称与仓库地址；SHALL NOT 依赖或编造未发布的版本号。

#### Scenario: 请求携带 User-Agent

- **WHEN** 应用向在线歌词来源发起查询
- **THEN** 请求头包含 `music-tui` 与当前仓库地址
- **AND** 不包含过期或虚构的版本号
