# export-favorites

## 为什么

`--list-favorites` 只能输出到标准输出；用户想把收藏歌单导出为可被播放器识别的 M3U / CSV 文件时，只能依赖 `--export-playlist Favorites --export-out <路径>` 或手工重定向，且 `--list-favorites --export-out` 目前直接退出 2。

## 改什么

- `--list-favorites` 与 `--list-favorites-json` 支持 `--export-out <路径>`：按 `--query` / `--sort-by` / `--limit` 过滤、排序、截断后的收藏曲目写入扩展 M3U（`--absolute` 可写绝对路径；`--csv` 写 CSV，与 `--absolute` 互斥），`--dry-run` 预览 `Would export N tracks to <path>`，成功打印 `Exported N tracks to <path>`；收藏为空时写出只含 `#EXTM3U` 头的 M3U（或表头 CSV）。
- `--csv` 与 `--absolute` 的允许模式加入 `--list-favorites`（带 `--export-out` 时）；`--export-out` 校验与帮助文本、README 行同步更新；`runListFavorites` 新增导出路径参数，继续委托 `runPlaylistTracks`。

## 不做

- 不改变 `--favorite` / `--unfavorite` / `--clear-favorites` 语义；不新增旗标。
