## 决策

在 `settingsReloadLibrary` 成功分支设置 `a.musicDir = candidate` 之后，调用 `SetValue(a.musicDir)` 与 `SetValue(a.chip8Options)` 规范化两个文本输入框；与提交确认路径的规范化保持一致。

## 备选方案

- 仅在渲染时裁剪显示：输入框内部仍保留带空白的原始输入，再次进入编辑态仍为脏值。

## 取舍

在保存点规范化，与取消/无效路径的恢复逻辑共享同一不变量：浏览态输入框值等于生效配置。
