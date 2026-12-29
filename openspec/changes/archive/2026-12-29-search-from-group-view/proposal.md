## Why

在 Albums / Artists 分组视图下无法按 `/` 发起搜索，用户必须先切回 Tracks 视图再搜索；而搜索完成后又需要手动切回分组视图。

## What Changes

- 键位注册表把 `library.search`（`/`）加入 `scopeGroup`，分组视图可直接发起搜索。
- 在分组视图按下 `/` 后输入查询时沿用既有的搜索切换逻辑：自动切到平铺曲目结果并记住原分组视图，清空或取消搜索后恢复到原分组视图。
- 更新 keybinding-system 规格（分组视图动作白名单说明）、library-browsing 规格（分组视图发起搜索行为）与 README 生成键位表。
