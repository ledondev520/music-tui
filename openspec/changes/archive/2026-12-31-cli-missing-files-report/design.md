# Design: 缺失文件报告

## 关键决策
- **按路径检验**：用 `os.Stat` 判断曲目路径是否可访问（文件不存在或不可访问均记为缺失），与 `--sync` 扫描时文件不存在的判定一致；不跟随曲目去重或过滤，保留原始库顺序。
- **JSON 结构复用 `--search-json` 字段**：`id`、`artist`、`title`、`album`、`path`、`format`、`duration_ms`，使脚本可共用同一 schema；`artist` 使用 `cliTrackArtist`，`format` 使用 `jsonTrackFormat`。
- **只读**：不调用任何写 store 方法；与 `--stats` 等只读模式同级放入 `modeCount`。

## 备选方案
- 在 `--check-db` 中加入文件检查：语义混杂（数据库完整性 vs 磁盘文件），且破坏 `--check-db` JSON 契约，不采用。
- 只提供 JSON：文本模式方便人类快速浏览，二者共享同一收集函数，成本低。

## 跨文档
- `openspec/specs/cli-launcher/spec.md` 通过 delta 新增需求；`README.md` 命令行表新增行；`CHANGELOG.md` 记录。
