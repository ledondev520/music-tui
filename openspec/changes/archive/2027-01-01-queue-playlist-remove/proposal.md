# queue-playlist-remove

## 为什么

`--queue-playlist <名称>` / `--queue-playlist-next <名称>` 可以把整个歌单加入队列，但想去掉某个歌单在队列中的曲目时只能用 `--queue-remove` 逐个路径传入。

## 改什么

- 新增可重复旗标 `--queue-remove-playlist <名称>`：从持久化队列移除该歌单包含曲目的全部队列条目（按曲库 ID 匹配；未知歌单报错退出 1；已不在队列的曲目忽略），支持 `--dry-run` 预览 `Would remove N tracks from the queue`，未命中打印 `Removed 0 tracks from the queue` 并成功退出。
- 与 `--queue-remove` 可同时使用（先按路径再按歌单去重移除，计数为实际移除条目数）；与其他一次性模式互斥（退出 2）；空名称退出 2；帮助与 README 生成文档更新。

## 不做

- 不改动 `--queue-playlist*` 入队语义；不新增 TUI 键位。
