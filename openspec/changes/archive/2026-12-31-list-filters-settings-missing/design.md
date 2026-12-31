# Design
- `--query` 校验条件追加 `!missingFilesSet && !missingFilesJSONSet && !listSettingsSet && !listSettingsJSONSet`，错误文案补充 `--missing-files` 与 `--list-settings`。
- `--sort-by` 校验：新增设置键值排序字段 `key` / `value`（`validSettingsSortBy`），仅当 `listSettingsSet || listSettingsJSONSet` 时使用该字段集；缺失文件与其他列表仍走 `validSortByField`。
- `--limit` 校验条件追加 `!missingFilesSet && !missingFilesJSONSet && !listSettingsSet && !listSettingsJSONSet`。
- `runMissingFiles(st, query, sortBy string, limit int, ...)` 与 `runMissingFilesJSON(st, query, sortBy string, limit int, ...)`：`collectMissingFiles` 后依次 `filterTracksByQuery`、`sortTracksByField`、`applyLimit`。
- `runListSettings(st, query, sortBy string, limit int, ...)` / `runListSettingsJSON(...)`：`st.AllSettings()` 得到键值对，按查询（`query` 先 `strings.Fields` 拆词，全部词都需出现在 `key` 或 `value` 的小写形式中；无词则不过滤）过滤；排序 `key`（键升序，默认）/ `value`（值升序，键升序兜底）；`applyLimit` 截断。JSON 输出仍为对象，保留键序无关。
- `settKeyValue` 轻量结构 + `sortSettingsPairs`、`filterSettingsPairs` 辅助放入 `cli_data.go`。

## 验收
- `go test ./cmd/music-tui -run 'TestParseArgsListFilters|TestRunListFilters'`。
