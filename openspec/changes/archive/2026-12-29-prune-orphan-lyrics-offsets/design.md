## Context

`PruneMissing` 已在删除 `tracks` 行后执行 `DELETE FROM playlist_tracks WHERE track_id NOT IN (SELECT id FROM tracks)` 清理孤儿歌单引用。歌词偏移以 `lyrics_offset.` 前缀存在 `settings` 表中，同样只会在 prune 后失联。

## Decisions

- 在 `PruneMissing` 内部、删除 tracks 行之后追加一条 `DELETE FROM settings WHERE key LIKE ? AND SUBSTR(key, length(?)+1) NOT IN (SELECT id FROM tracks)`，参数用 `KeyLyricsOffsetPrefix + "%"` 与 `KeyLyricsOffsetPrefix`，通过 `store.KeyLyricsOffsetPrefix` 常量保证前缀单一来源。
- 不单独暴露公共方法：清理只应在 prune 语义下发生，避免调用方误删。测试经由 `PruneMissing` 覆盖。
- 用 `ESCAPE` 处理前缀中的特殊字符：常量 `lyrics_offset.` 不含 LIKE 通配符（`.` 不是通配符），无需转义。

## Risks / Trade-offs

- 若用户手动在别处写了 `lyrics_offset.` 前缀的非偏移记录会被清理；该前缀属本应用保留键空间，可接受。
