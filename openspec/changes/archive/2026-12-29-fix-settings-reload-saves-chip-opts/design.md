## Context

`settingsCommitField` 中 p2chip 选项保存分支：
```go
if a.settingsActive == settingsFieldChipOpts && newOpts != a.chip8Options {
    a.chip8Options = newOpts
    if a.st != nil { a.saveSetting(store.KeyChip8Options, newOpts) }
    a.chipPath, a.chipOrigin = "", ""
}
```
`settingsReloadLibrary` 清除了 `settingsEditing` 并只处理 `musicDirInput`。

## Goals / Non-Goals

- Goals：重扫前持久化当前编辑字段；保持目录校验失败时不开扫描。
- Non-Goals：不改 `settingsCommitField` 的目录校验与提示文案。

## Decisions

- 新增 `func (a *App) saveChipOptions(opts string)` 封装上述分支并在两处调用；`settingsReloadLibrary` 先按 `settingsActive` 处理 chip 选项（trim 后对比），再处理目录；最后统一 `reloadLibrary()`。
- 备选：在 `settingsReloadLibrary` 直接调用 `settingsCommitField`——它会提前把 `settingsEditing=false` 并返回 nil，且对目录无效时报错返回 nil，导致不触发扫描，与规格「当前输入先保存并开始同步」冲突，否决。

## Risks / Trade-offs

- 低风险：仅影响设置编辑态的 Ctrl+R 路径。
