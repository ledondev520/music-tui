## Context

`settings` 表键为 `key TEXT PRIMARY KEY, value TEXT`。SQLite 对固定小数量
参数的单条 `SELECT ... WHERE key IN (?,?,...)` 查询是一次 B-tree 查找区间
扫描，远快于 N 次独立 `QueryRow`。

## Decisions

- 签名：`func (s *Store) GetSettings(keys ...string) (map[string]string, error)`。
- 空 `keys` 直接返回空 map，不访问数据库。
- 去重键后构造占位符；扫描行写入结果 map。
- `applyGlobalPrefs` 与 `restorePreferences` 保留原签名（测试直接调用），
  内部各调用一次 `loadSettingMap(st, keys...)` 批量读取所需键，再交给
  map 版本实现（`applyGlobalPrefsMap` / `restorePreferencesMap`）解析，
  把启动时的 ~12 次单键查询降为 2 次批量查询。

## Risks

- 键常量集中定义在 `store/settings_keys.go`，新增键时需加入启动键列表；
  缺失的键按原逻辑回退默认值，不会报错。
