# Design: 歌单列表 JSON 输出

## 结构

```json
[
  {"name": "Favorites", "tracks": 0, "duration_ms": 0, "favorites": true, "id": "favorites"},
  {"name": "Road", "tracks": 2, "duration_ms": 600000, "favorites": false, "id": "..."}
]
```

`--list-playlists-json` 输出数组（空库为 `[]`，非 `null`，`make(..., 0, len)` 保证），字段固定顺序；`favorites` 表示 `pl.ID == store.FavoritesPlaylistID`。`id` 供后续脚本定位；`--list-playlists` 文本不变。

## 参数

布尔 flag `--list-playlists-json` 加入 `modeCount` 列表；与 `--list-playlists` 同时出现时因 legacyCount 合计 > 1 报错（`case listPlaylistsJSONSet:` 分支先行匹配，输出可读错误并退出 2）。
