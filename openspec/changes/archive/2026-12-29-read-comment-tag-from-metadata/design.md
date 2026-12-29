## 决策

使用 `dhowden/tag` 的 `Metadata.Comment()` 读取注释标签，不再把 `Metadata.Lyrics()` 赋给 `Comment`。`Comment()` 在 ID3v2 中读取 COMM 帧文本、在 Vorbis/FLAC 中读取 COMMENT、在 MP4 中读取 ©cmt，正是曲目信息浮层 `label_comment` 所需语义；内嵌歌词继续由 `internal/lyrics` 的 `loadUSLT` 负责。

## 备选方案

- 仅对 MP3 用 bogem/id3v2 读取 COMM：会重新引入两套标签库并行，且 FLAC/OGG 的 COMMENT 仍拿不到。
- 把注释字段改名为 Lyrics：曲目信息浮层语义是元数据注释，改名会丢失真实注释且与数据库列名不符。

## 取舍

改一行读取来源并更新测试，同时覆盖“只有 USLT 时注释为空”和“COMM 与 USLT 共存时注释取 COMM”两种场景。
