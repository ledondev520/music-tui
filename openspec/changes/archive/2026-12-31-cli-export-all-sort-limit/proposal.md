# 批量导出歌单支持 --query / --sort-by / --limit

## Why
上一轮让 `--export-playlist` 与 `--export-queue` 支持了 `--query` / `--sort-by` / `--limit`，但批量导出 `--export-all-playlists` 仍只能原样写出每个歌单；想把全部歌单按统一规则（如只导出含某关键词的曲目、按标题排序、每单只留前 N 首）备份或分享时还得逐单执行。与单歌单导出的修饰旗标保持一致即可复用同一过滤 / 排序 / 截断流水线。

## What Changes
- `--export-all-playlists`（含 `--export-dir`、`--absolute`）接受 `--query <查询>`、`--sort-by <字段>` 与 `--limit <N>`：对每个歌单依次按查询过滤、按共享曲库排序语义排序、截断为前 N 首后再写出各自的 M3U（空结果的歌单仍写出仅含 `#EXTM3U` 头的文件）；摘要 `Exported N playlists to <目录>` 不变，文件名与不覆盖规则不变。
- `--query`、`--sort-by`、`--limit` 校验允许 `--export-all-playlists` 配对；未知字段、空白查询、非正整数或与其他一次性模式混用仍以 2 退出。

## Capabilities
- `cli-launcher`：新增「批量导出过滤排序截断命令行」。

## Impact
- 代码：`cmd/music-tui/cli_playlist.go`、`cli_args.go`、`main.go` 与测试。
- 文档：`README.md`、`CHANGELOG.md`。

## Non-Goals
- 不改变 `--export-dir` 的默认目录与 `-2`/`-3` 去重命名规则，不新增旗标。
