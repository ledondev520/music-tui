## Why

设置面板编辑态按 `Ctrl+R`（`global.reload`）时，`settingsReloadLibrary` 先把输入值直接写入 `a.musicDir` 再校验目录是否存在：

- 输入不存在的路径时虽然提示「目录不存在」，`a.musicDir` 已被替换为无效路径，后续普通 `Ctrl+R`、状态栏与退出保存的会话上下文都指向不存在的目录，而数据库里的 `music_dir` 仍是旧值。
- 输入为空时回退到输入框占位符 `"/path/to/music"` 当作真实路径做校验，而普通提交（`Enter`）对空输入是保留当前目录；两条路径语义不一致。

## What Changes

- 校验通过后才更新 `a.musicDir` 并持久化；校验失败时不修改内存目录。
- 空输入沿用当前 `a.musicDir`（与 `Enter` 提交空输入保持旧目录一致），不再把占位符当路径。
- 新增测试覆盖「编辑态重扫保留旧目录与已保存值」和「有效路径更新并持久化」。

## Capabilities

- `settings-session`：明确设置编辑态重扫的目录校验与空输入语义。

## Impact

- 文件：`internal/tui/keys.go`、`internal/tui/keys_handlers_test.go`、`openspec/specs/settings-session/spec.md`（通过 delta）。
- 不受影响：设置面板 Enter 提交、普通视图的 `Ctrl+R` 重扫。
