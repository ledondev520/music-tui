# Design: 曲目信息展示文件大小

## 扫描与存储

`parseTrack` 调用 `os.Stat(path)` 读取 `Size()` 写入 `Track.Size`（失败为 0）。`tracks` 表新增 `file_size INTEGER NOT NULL DEFAULT 0`（迁移 9），`upsertTrackSQL` 与全部曲目查询同步读写。旧行默认 0，文件被重新解析后补齐，不强制重扫。

## 展示

`formatFileSize(n int64) string`：n <= 0 返回 ""；小于 1024 显示 `<n> B`；否则按 1024 进制换算到 KB/MB/GB/TB，保留一位小数并去掉末尾 `.0`（如 `3.5 MB`、`4 MB`、`512 KB`）。浮层以 `label_file_size`（EN `File size` / ZH `文件大小`）行显示在 Format 行与 Audio 行之间；空值省略。

## 取舍

使用 1024 进制与一位小数，符合文件管理器常见显示；不依赖外部库。
