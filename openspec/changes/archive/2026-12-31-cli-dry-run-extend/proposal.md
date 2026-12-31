# Proposal: 扩展 --dry-run 到排序、随机重排、复制、合并、改名、去重、队列入站与按查询增删歌单

## Why
`--dry-run` 目前只覆盖清理类、`--delete-playlist`、`--queue-remove`/`--queue-prune` 与 `--playlist-add`/`--playlist-remove` 这些增删操作。用户在执行破坏性顺序变更（`--sort-playlist` 会重写顺序、`--shuffle-playlist` 打乱顺序、`--dedupe-playlist` 删除重复曲目、`--merge-playlist` 会新建或追加歌单、`--copy-playlist` 会新建歌单、`--rename-playlist` 破坏旧名引用、`--queue-reverse`/`--queue-move`/`--sort-queue`/`--queue-playlist` 改动持久化队列）前，无法先安全预览影响面；与脚本化场景（先 `--dry-run` 检查、再真实执行）相比存在明显缺口。参考 ripgrep/restic/docker 等成熟 CLI 的通用 `--dry-run` 约定：所有会写入数据的模式都应支持预览且摘要与真实执行同口径。

## What Changes
- 把 `--dry-run` 扩展为适用于以下一次性写模式：`--sort-playlist`、`--shuffle-playlist`、`--copy-playlist`、`--merge-playlist`、`--rename-playlist`、`--dedupe-playlist`、`--dedupe-all-playlists`、`--queue-playlist`、`--queue-playlist-next`、`--queue-move`、`--queue-reverse`、`--sort-queue`、`--playlist-add-search`、`--playlist-remove-search`（以及已有模式）。
- 每个模式的 dry-run 只读执行相同的参数校验、歌单查找、队列读取和曲库匹配，打印与真实执行一致但带 `Would ` 前缀的摘要行，退出 0，不改动任何数据。
- 无改动时同样打印 `Would ...` 摘要（如 `Would sort 0 tracks in ...`、`Would queue 0 tracks ...`）。
- 校验错误（歌单不存在、曲目不在库、队列项不在队列等）在 dry-run 下仍返回非 0 退出码（与真实执行一致）。
- `--dry-run` 单独出现或与不支持的模式（如 `--stats`、`--history`、`--search`）同用时仍以退出码 2 退出。新增对组合的允许列表并更新帮助文本与 README 说明。
- README：在「命令行 / Command Line」修饰旗标说明与 Playlists/Play queue 表的 dry-run 列说明中补充新支持的模式；`--help` 中 `--dry-run` 说明更新。

## Capabilities
- `cli-launcher`：修改「清理类命令行试运行」「歌单与队列写操作试运行」「写操作试运行摘要与校验」三个 Requirement，并新增「排序与重排试运行」「歌单管理试运行」「队列写操作试运行」需求，规定各模式的 `Would ...` 摘要文案与不修改数据的保证。

## Impact
- `cmd/music-tui/main.go`：新增/扩展 14 个 `run*` 函数的 `dryRun` 参数与摘要输出，`parseArgsFull` 中 `--dry-run` 允许模式列表与帮助文本，`cliArgs` 透传 `dryRun`。
- `cmd/music-tui/main_test.go`：新增覆盖这些模式 dry-run 解析与输出的测试。
- `README.md`、`CHANGELOG.md`。

## Non-Goals
- 不改变不带 `--dry-run` 时的任何真实执行行为与摘要文案。
- 不为只读模式（`--stats`、`--history`、`--search`、`--queue-tracks` 等）支持 `--dry-run`。
- 不修改 `--export-*`、`--import-*`、`--set-setting`、`--lyrics-offset`、`--sync` 等模式的 dry-run。
