## 决策

在 `settingsCommitField` 末尾统一把正在编辑的字段输入框同步为生效值：音乐目录分支结束后 `musicDirInput.SetValue(a.musicDir)`；p2chip 选项分支结束后 `settingsInput.SetValue(a.chip8Options)`。由于浏览态渲染直接使用输入框值，这一规范化保证浏览态与持久化值一致，同时保持取消/无效提交的既有还原逻辑。

## 备选方案

- 只在渲染时裁剪显示：输入框内部仍是脏值，再次进入编辑态仍带空白。

## 取舍

统一在提交点规范化，改动小且行为一致。
