## Why

在设置面板循环切换格式偏好后，`applyFilter()` 会重建过滤列表，光标位置 `cursorPos` 可能指向完全不同的曲目（例如从 `all` 切到 `lossless_first` 后去重改变索引），但选中的行滚动文本 `mqRow` 没有重新同步；关闭设置面板后 Local 列表高亮行会先显示旧曲目的文本，直到下一次移动光标才恢复。此外，若歌单「添加曲目」面板正打开，其 `addResults` 仍按旧格式偏好筛选。

## What Changes

- 格式偏好切换分支在 `applyFilter()` 之后调用 `syncRowMarquee()`；若处于歌单添加曲目面板则同时调用 `applyAddFilter()`。
- 新增测试：格式偏好切换后 `mqRow` 文本与新光标曲目一致，且打开的添加面板按新格式偏好重建结果。
- 更新 `settings-session` 规格「设置面板字段」补充格式偏好切换后的刷新场景。

## Capabilities

- `settings-session`：格式偏好切换后列表光标行滚动文本与添加曲目面板结果立即与新过滤列表一致。

## Impact

- 文件：`internal/tui/keys_settings.go`、`internal/tui/keys_handlers_test.go`。
- 不受影响：持久化、分组缓存重建逻辑、光标夹紧规则。
