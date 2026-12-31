# Proposal: 歌单比较 JSON 输出

## Why

`--playlist-diff` 只有文本输出；脚本化比较两个歌单需要结构化结果。其他列表类一次性模式（`--list-playlists-json`、`--playlist-tracks-json`、`--queue-json`）均已有 JSON 变体，缺 `--playlist-diff-json`。

## What Changes

- 新增一次性模式 `--playlist-diff-json <源歌单>` 配合 `--against-playlist <另一歌单>` 与 `--common` / `--only-in-target`，输出 JSON 对象：
  ```json
  {
    "source": "A",
    "target": "B",
    "mode": "source_only | common | target_only",
    "count": N,
    "tracks": [{"id","artist","title","path","duration_ms","format"}]
  }
  ```
- 曲目对象字段与 `--playlist-tracks-json` 一致（`artist` 回退专辑艺术家并清理控制字符、`format` 未知为 `Unknown`、时间毫秒）。
- `source` / `target` 为解析后的规范显示名（`favorites` 不区分大小写显示为 `Favorites`）。
- 空结果为 `"tracks": []`、`"count": 0`；退出 0。
- 与 `--playlist-diff` 及其他模式互斥（退出 2）；参数校验复用同一套（缺 `--against-playlist`、空白名称、`--common` 与 `--only-in-target` 同用、只给 `--common`/`--only-in-target` 无 `--playlist-diff-json`）。
- 帮助（Playlists 组）、README、测试、spec delta 更新。

## Impact

- `cmd/music-tui/main.go`（flag、cliArgs 字段、校验、dispatch、`runPlaylistDiffJSON`、共享 diff 计算 helper 抽取）
- `cmd/music-tui/main_test.go`（help flag 列表）
- 新增 `cmd/music-tui/main_playlist_diff_json_test.go`
- `README.md`、`CHANGELOG.md`、`openspec/specs/cli-launcher/spec.md`
