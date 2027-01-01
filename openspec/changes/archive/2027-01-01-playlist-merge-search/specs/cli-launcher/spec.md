## ADDED Requirements

### Requirement: 按查询过滤后合并歌单命令行

命令行 SHALL 允许 `--merge-playlist <源> --into-playlist <目标>` 与 `--query <查询>`、`--sort-by <字段>`、`--limit <N>` 同用：先对源歌单曲目按共享搜索语义过滤、按字段排序并截断，再把结果合并到目标歌单（跳过目标已有曲目）；目标歌单不存在时用过滤后的子集新建；`--dry-run` 仅打印 `Would merge <N> tracks into <目标>` 预览且不写库；未知源歌单退出 1；缺少 `--into-playlist`、源与目标同名或与其他一次性模式组合时退出 2；帮助输出 SHALL 保留该选项。

#### Scenario: 过滤后合并到已有歌单

- **WHEN** 源歌单含 A、B、C，目标歌单含 A，用户运行 `--merge-playlist 源 --into-playlist 目标 --query g:Jazz`
- **THEN** 仅匹配爵士的源歌单曲目参与合并，已在目标中的曲目被跳过，并打印 `Merged N tracks into 目标`

#### Scenario: 排序截断与预演

- **WHEN** 用户运行 `--merge-playlist 源 --into-playlist 目标 --sort-by title --limit 1 --dry-run`
- **THEN** 只预览排序截断后一首曲目的合并，输出 `Would merge <N> tracks into 目标` 且目标歌单不变

#### Scenario: 非法组合

- **WHEN** 用户运行 `--merge-playlist 源 --query x`（缺少 `--into-playlist`）或 `--merge-playlist 源 --into-playlist 目标 --query x --stats`
- **THEN** 退出 2 并向标准错误输出可读错误
