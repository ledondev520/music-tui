## MODIFIED Requirements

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
