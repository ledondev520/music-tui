## ADDED Requirements

### Requirement: 批量导出歌词命令行

命令行 SHALL 支持一次性模式 `--export-all-lyrics`：按曲库顺序遍历（可配合 `--query` 与 `--limit`），把有本地歌词的曲目写出到 `--export-dir`（缺省为数据目录下的 `lyrics-export`），无本地歌词的曲目跳过并计数。标准输出打印 `Exported <N> lyrics files to <目录> (skipped <M> tracks without lyrics)`；`--dry-run` SHALL 只打印对应的 `Would export ...` 摘要且不创建目录或写文件；与其他一次性模式组合时退出 2；帮助输出 SHALL 列出该选项。

#### Scenario: 导出同步与纯文本歌词

- **WHEN** 曲库包含一首带相邻 `.lrc` 和一首带纯文本歌词的曲目，用户运行 `--export-all-lyrics --export-dir /tmp/lyr`
- **THEN** `/tmp/lyr` 下生成对应的 `.lrc` 与 `.txt` 文件
- **AND** 输出 `Exported 2 lyrics files to /tmp/lyr (skipped 0 tracks without lyrics)`

#### Scenario: 跳过无歌词曲目与重复导出

- **WHEN** 曲库另有一首没有本地歌词的曲目，用户再次运行同一导出
- **THEN** 输出 `Exported 2 lyrics files to /tmp/lyr (skipped 1 tracks without lyrics)`
- **AND** 已存在且内容相同的文件不被重写（修改时间不变）

#### Scenario: 预览与过滤

- **WHEN** 用户运行 `--export-all-lyrics --export-dir /tmp/lyr --query title --limit 1 --dry-run`
- **THEN** 只统计过滤后的曲目并打印 `Would export <N> lyrics files to /tmp/lyr (...)` 且不创建目录

### Requirement: 批量歌词文件命名与格式

批量导出的歌词文件名 SHALL 取 `<艺术家> - <标题>`（无艺术家时仅标题）经 `SanitizeFilename` 处理；同步歌词 SHALL 写为 `.lrc`，每行 `[MM:SS.CC] 文本` 并应用该曲目已保存的歌词偏移（夹紧到不小于 0）；纯文本歌词 SHALL 写为 `.txt`，按原文逐行输出且不应用偏移。同名不同内容 SHALL 依次追加 `-2`、`-3` 后缀；目标文件已存在且内容完全相同时 SHALL 跳过写入。

#### Scenario: 同步歌词应用偏移

- **WHEN** 同步歌词曲目保存了 +500ms 歌词偏移且首行时间为 100ms
- **THEN** 导出的 `.lrc` 中该行时间戳为加偏移后的 `[00:00.60]`
- **AND** 负偏移使时间戳小于零时夹紧为 `[00:00.00]`

#### Scenario: 同名冲突与纯文本

- **WHEN** 两首不同曲目得到相同导出文件名且内容不同
- **THEN** 第二个文件追加 `-2` 后缀写出
- **AND** 纯文本歌词写出为 `.txt` 且内容不含时间戳
