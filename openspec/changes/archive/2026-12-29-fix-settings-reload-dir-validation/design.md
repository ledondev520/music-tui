## Context

`settingsReloadLibrary` 同时承担「保存目录」与「触发重扫」两件事。现有实现先给 `a.musicDir` 赋值再 `os.Stat`，失败分支只写状态栏，留下被污染的内存状态。

## Goals / Non-Goals

- Goals：失败时内存设置与持久化设置保持一致；空输入不误用占位符。
- Non-Goals：不改变 `settingsCommitField` 的校验与提示文案；不自动创建目录。

## Decisions

- 用局部变量 `candidate` 完成 trim、空值回退当前目录与 `os.Stat` 校验；全部通过后才写入 `a.musicDir` 与 `store.KeyMusicDir`。
- 校验失败沿用现有 `dir_not_found` 提示并保持设置面板打开。
- 备选：空输入时清空目录——会使应用无法扫描任何曲库，且与 Enter 提交语义不一致，否决。

## Risks / Trade-offs

- 低风险：仅修复失败分支的内存污染与空输入回退。
