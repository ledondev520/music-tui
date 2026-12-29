## Why

除搜索框外，其他文本输入（歌单新建/重命名、添加曲目搜索、设置编辑、浮层新建歌单）在 `textinput.Focus()` 后收到首次 `cursor.BlinkMsg` 时，`Update` 没有把该消息转发给对应输入框，导致光标闪烁命令链中断（输入框光标不再闪烁，且 `Update` 返回 nil 命令）。

## What Changes

- `Update` 新增 `cursor.BlinkMsg` 分支：按当前输入态把消息转发给对应 textinput（设置编辑目录/选项、浮层新建歌单、歌单命名、添加曲目搜索、曲库搜索），并返回其续期命令。
- 更新 keybinding-system 规格：所有文本输入作用域的输入框均接收光标闪烁消息并持续闪烁。
