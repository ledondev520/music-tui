# Design: 清空运行时状态的命令行

## 参数与校验

三个布尔 flag 各自通过 `flagProvided` 识别并计入 `modeCount`，因此在冲突判定中天然与所有其他一次性模式互斥（含彼此）。分发位于 TUI 初始化之前的既有一次性模式链中，执行后关闭数据库并退出。

## 行为

- `runClearQueue`: 读取 `store.KeyQueueIDs`，用 `parseQueueIDs` 解码；有值则 `SetSetting(KeyQueueIDs, "[]")` 或删除设置，打印 `Cleared N queued tracks`。为与 TUI 持久化格式一致，优先写入 `"[]"`。
- `runClearHistory`: `HistoryCount` 取数量后 `ClearHistory`，打印 `Cleared N history entries`。
- `runClearStats`: 通过 `TopPlayedTracks(0)` 计数后 `ClearPlayStats`，打印 `Cleared N play stats`。

## 帮助文本与错误

`--help` 列出三个开关；底层数据库错误输出 `music-tui: clear queue: …` 等并以 1 退出。

## 取舍

不清空歌单或设置中的歌词偏移；只复位用户明确点名的运行时状态。
