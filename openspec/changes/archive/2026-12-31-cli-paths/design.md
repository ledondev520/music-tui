# Design: 命令行输出应用数据路径

## 关键决策

- **路径函数复用**：依次调用 `store.DataDir()`、`st.Path()`、`store.CoverCacheDir()`、`store.LyricsCacheDir()`，与 TUI/其他命令行的实际路径来源一致；这些函数按既有行为创建目录（`DataDir` 已因打开数据库被创建）。
- **`music_dir` 取自设置**：`st.GetSetting(store.KeyMusicDir)` 原样输出（未设置时为空字符串）；不调用 `resolveMusicDir`（它依赖位置参数与 `~/Music` 探测，不在一次性模式语义中）。
- **JSON 结构体 `pathsJSON`**：五个字段均为 string，`json.MarshalIndent` 输出后补换行，与其他 `--*-json` 模式一致。
- **互斥**：两个旗标计入 `modeCount`，冲突分支分别打印 `--paths` / `--paths-json` 不可与其他模式组合。

## 备选方案

- 并入 `--stats` / `--stats-json`：路径不是统计，且会改变既有输出契约，放弃。
