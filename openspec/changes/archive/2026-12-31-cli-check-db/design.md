# Design: 命令行检查数据库完整性

## 关键决策

- **归一化 `IntegrityCheck`**：`PRAGMA integrity_check` 正常返回单行 `ok`；`Store.IntegrityCheck()` 在结果恰为 `["ok"]` 时返回空切片 `nil, nil`，否则返回所有问题行。调用方以 `len(msgs)==0` 判定健康。
- **摘要统计复用**：`Tracks` 用 `AllTracks()` 长度；`Playlists` 用 `GetPlaylists()` 排除收藏计数（与 `--stats-json` 同口径）；`History` 用 `HistoryCount()`；`Settings` 用 `AllSettings()` 长度。
- **损坏时仍输出 JSON**：`--check-db-json` 在 `ok=false` 时也序列化对象（含 messages）再以 1 退出，方便脚本解析失败原因。
- **运行期错误**（数据库无法打开或 PRAGMA 报错）：向 stderr 打印可读错误并以 1 退出，不输出摘要。

## 备选方案

- 直接暴露 `sqlite3` 外部命令：需要用户安装且不一定存在，放弃。
