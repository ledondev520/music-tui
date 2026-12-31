# Design: 单曲信息命令行

## 决策

- 为避免 CLI 与 TUI 两套格式化漂移，把 `formatFileSize(n int64) string` 与 `formatAudioInfo(t *library.Track) string` 迁移到 `internal/library` 导出为 `FormatFileSize` / `FormatAudioInfo`（TUI 保留薄包装或直接调用；golden 测试保证输出不变）。
- 文本输出使用多行 `标签: 值` 布局（英文标签与现有 CLI 输出一致，不依赖 i18n）：`Title:`、`Artist:`、`Album artist:`、`Album:`、`Year:`、`Track:`、`Genre:`、`Format:`、`Duration:`、`Size:`、`Audio:`、`ID:`、`Path:`、`Added:`、`Play count:`、`Last played:`；空值行仍打印标签后跟空字符串以保持稳定行数（脚本可 `grep '^Size:'`），未知时间为空。
- 时长复用 CLI 的 `formatTotalDuration`（H:MM:SS）；JSON 时长/大小/属性为原始数值（ms/bytes/Hz/channels/bits）。
- 查找复用 `resolveCLITrackIDs` 风格：清理路径后与 `AllTracks` 比较；重复路径取第一首。
- `--track-info-json` 与 `--track-info` 各自独立模式，加入 `modeCount` 与冲突 `switch`。

## 备选

- 在 `--playlist-tracks-json` 里扩展全部字段：列表输出体积大且与单曲查询场景不同，弃用。
