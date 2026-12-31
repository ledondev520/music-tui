# Proposal: 列出已保存的歌词偏移

## Why

`--lyrics-offset <路径> --offset-ms <毫秒>` 可设置单曲歌词偏移，`--clear-lyrics-offsets` 可清空全部，但无法查看当前保存了哪些偏移（脚本无法审计/备份，用户排查“为什么这首歌歌词提前”需要逐个查询）。已有 `--get-setting` 只能按精确键查询，而歌词偏移键带曲目 ID 后缀。

## What Changes

- 新增 `--list-lyrics-offsets`：打开本地数据库后列出所有 `lyrics_offset.*` 设置，每行 `曲目路径<TAB>偏移毫秒<TAB>偏移秒数（带符号一位小数，如 +1.5s）`，按曲目路径升序；曲目已不在曲库的孤立偏移键跳过（不显示），并打印汇总 `<N> lyrics offsets`；无偏移只打印 `0 lyrics offsets`。
- 新增 `--list-lyrics-offsets-json`：输出 JSON 数组（无偏移 `[]`），每项 `track_id`、`path`（孤立键为 `null`）、`offset_ms`（整数，可从设置原值直接解析，非法值按 0）。
- 两者与其他一次性模式互斥，冲突退出 2；读取失败退出 1。

## Capabilities

- `cli-launcher`: 新增歌词偏移列表命令行要求。

## Impact

- 受影响代码：`internal/store/db.go`（新增 `SettingsWithPrefix(prefix string) (map[string]string, error)`）、`cmd/music-tui/main.go`（含帮助 Settings & data 组）、`cmd/music-tui/main_test.go`、`README.md`。

## Non-Goals

- 不支持筛选/排序参数。
- 不改变偏移持久化格式。
