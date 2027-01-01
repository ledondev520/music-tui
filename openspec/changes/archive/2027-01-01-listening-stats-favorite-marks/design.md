# Design: listening-stats-favorite-marks

- 复用既有 `a.favoriteMark(id)`：返回 2 列字符串与 `ok`（未加载时为 `false`）。`renderListeningStatsTopRow` 增加 `favMark string, favOK bool` 参数；行首写入标记后再写编号列，`rowW` 计算加 `favW = 2`（`favOK` 时）。
- 调用点只为 `TopTracks` 行传入 `a.favoriteMark(tr.ID)`（过滤后 ID 仍有效）；艺术家、专辑、曲风行传 `"", false` 保持既有输出。
- `L` 触发收藏后现有 `favoriteChangedMsg` 走 `setFavoriteMembership` 更新 `favoriteSet`，渲染每帧读取，故标记立即刷新；无需额外状态。
- 当前用 `renderListeningStatsTopRow` 的测试如断言精确宽度需相应调整；未加载收藏集合时 `favOK=false` 输出逐字节不变。
