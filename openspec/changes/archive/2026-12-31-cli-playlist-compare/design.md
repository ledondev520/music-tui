# Design: 歌单差集与交集命令行

## 决策

- 三个集合由两个歌单曲目 ID 集合计算：`onlySrc = src \ tgt`、`common = src ∩ tgt`、`onlyTgt = tgt \ src`；行输出按源歌单（或目标歌单）的曲目顺序遍历过滤。
- 输出格式与 `--playlist-tracks` 对齐（`艺术家<TAB>标题<TAB>路径` + 摘要行），方便脚本复用同一解析；摘要行（`N tracks in <源> only` / `N common tracks` / `N tracks in <另一> only`）与 `--playlist-tracks` 的 `<N> tracks` 风格一致。
- 修饰旗标 `--common` / `--only-in-target` 互斥（同时给出退出 2）；`--common` / `--only-in-target` 未配 `--playlist-diff` 时退出 2。
- `--playlist-diff` 与 `--against-playlist` 必须成对出现，任一为空退出 2。

## 备选

- 用 `--diff-playlist-for` 之类的命名对：现有命名习惯 `--merge-playlist` / `--into-playlist`，采用 `--playlist-diff` / `--against-playlist` 语义更直观。
