# Design: 设置项命令行读写

## 参数

- `--get-setting <key>`：`flagProvided` 且去空白后为空 → 退出 2（`music-tui: --get-setting requires a key`）。
- `--set-setting <key>=<value>`：自定义 `flag.Value` 收集成切片；每项在首个 `=` 处切分，键去空白后为空或没有 `=` → 退出 2（`music-tui: --set-setting requires key=value`）。值允许为空串与包含 `=` 的文本。
- 两者都计入 `modeCount` 实现与其他一次性模式的互斥；同时出现时按 `--get-setting` 分支报冲突。

## 行为

- `runGetSetting`: `GetSetting(key)` 后向 stdout 写入 `value + "\n"`；错误输出 `music-tui: get setting: …` 并以 1 退出。
- `runSetSettings`: 按顺序合并键值（后者覆盖前者）后一次 `SetSettings` 写入（单事务）；打印 `Set <N> settings`，N 为去重后的键数。

## 取舍

不做键白名单校验：设置表是通用键值存储，透传更灵活；`lyrics_offset.*` 等按曲目键仍建议用专门命令。
