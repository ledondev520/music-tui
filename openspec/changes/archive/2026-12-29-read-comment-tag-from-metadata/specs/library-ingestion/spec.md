## MODIFIED Requirements

### Requirement: 元数据与稳定标识

每个曲目 SHALL 记录路径派生的稳定 ID、标题、艺术家、专辑艺术家、专辑、年份、曲目编号、流派、注释、时长与格式。注释字段 SHALL 来自音频标签的注释标签（ID3 COMM / Vorbis COMMENT / MP4 ©cmt），SHALL NOT 用内嵌歌词（如 ID3 USLT / Vorbis LYRICS）填充；内嵌歌词仍由歌词加载路径独立读取。ID 在文件路径不变时 SHALL 保持稳定，不因重启或重新同步变化。

#### Scenario: 曲目标识稳定

- **WHEN** 同一路径的曲目被重新扫描
- **THEN** 其 ID 与上次一致

#### Scenario: 缺失标签

- **WHEN** 文件不含标题或艺术家标签
- **THEN** 曲目仍可入库并显示可用的空值占位
- **AND** 不影响按路径播放

#### Scenario: 注释与内嵌歌词区分

- **WHEN** 音频文件同时包含注释标签与内嵌歌词标签
- **THEN** 曲目的注释字段为注释标签内容
- **AND** 内嵌歌词不出现在注释字段中

#### Scenario: 仅含内嵌歌词

- **WHEN** 音频文件只有内嵌歌词标签而没有注释标签
- **THEN** 曲目的注释字段为空
- **AND** 内嵌歌词仍可被歌词加载路径读取
