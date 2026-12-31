# Design: 曲目信息展示音频属性

## 数据来源

`scannerDecoders` 返回的 `beep.Format` 已含 `SampleRate`、`NumChannels`、`Precision`（每采样字节数）。扫描时把三者转换为 `SampleRate`（Hz）、`Channels`、`BitsPerSample = Precision * 8` 写入 `Track`；解码失败保持 0，由界面层按未知处理。

## 存储

`tracks` 表新增 `sample_rate`、`channels`、`bits_per_sample` 三个 INTEGER 列（迁移 8），所有读取曲目的 SQL（AllTracks、RecentTrackEntries、TopPlayedTracks、GetPlaylistTracks）与写入的 upsert 语句同步更新。旧行的 0 值视为未知，不触发重新扫描。

## 展示

`formatAudioInfo(t)` 组合非零项：采样率以 kHz 表示并去掉多余小数（44100 → `44.1 kHz`，48000 → `48 kHz`，8000 → `8 kHz`）；声道数 1 显示 `Mono`，2 显示 `Stereo`，其余显示 `N ch`；位深显示 `N-bit`。各项以 ` · ` 连接，全空返回空串，浮层沿用现有 `row` 逻辑省略空值。

## 取舍

- 不展示码率：需要文件大小或解析码流，渲染路径不做文件 I/O。
- 不在渲染期重新读取文件：属性持久化到数据库，与时长一致。
