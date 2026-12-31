# Design

- `library.like`（`L`）当前 scopes 为 `scopeTracklist, scopeGroup, scopeOverlayRecent, scopeOverlayTopPlayed`；追加 `scopeOverlayQueue`。`actionLike` 在 `globalAction` 中统一处理并调用 `a.likeTarget()`，因此只需扩展 `likeTarget()`：`if a.activeOvl == overlayQueue { return a.queueCursorTrack() }`（第 383 轮已有 `queueCursorTrack`）。
- 浮层行渲染：检查三处行构建代码的宽度计算（队列：`numW` / `rowW`；最近：`numW+2+textW+timeW`；最常播放：`numW`+计数列）。加入 `favMark, favOK := a.favoriteMark(id)`；若 `favOK` 则 `favW = 2`，行宽/右对齐间隙计算都减去或加上 `favW`，并在写出序号/图标前写出 `favMark`（TrueColor 下用 `writeStyledOpen(&b, mauve, "", true)` 包裹心形，Ascii 直写；或者统一用 `ansiStyled(styledMark, mauve, "", true)` 当 favOK 且含心形，空白时直写两空格）。为简洁：写辅助 `writeFavoriteMark(b *strings.Builder, mark string, isHeart bool)`：空白直接写 `"  "`；心形在 TrueColor 写 mauve 加粗 SGR 后写 `mark` 重置，其它 profile 直接写 `mark`（Ascii 无色，ANSI 简化可接受或用 ansiStyled）。优先复用现有配色函数 `writeOpenFgBoldHex(b, mauve)` 与 `writeStyledOpen` 的检查方式；查看 TrueColor 直写风格后实现。
- 最近/最常播放浮层已有 `L` 绑定，标记列需计入其 `rowW` 与选中背景填充 padding（`padRight(raw.String(), innerW)` 已在 `rowW > innerW` 截断；选中行填充 `pad := innerW - rowW` 要包含 favW）。
- 列表头部的曲目收藏标记列尚未加载时（golden `newGoldenApp` 无 st）不显示，与第 388 轮一致。
- 队列浮层行代码中有 `missing` 条目（ID 不在曲库）时 `favoriteMark(id)` 按 ID 查询即可（未收藏则空白）。
- 帮助 golden/README 生成表自动因 `library.like` scopes 增加队列浮层分组行而更新。

## Verification

- 新测试：`overlay_favorite_marker_test.go`：三个浮层在 `favoriteSetReady` 后选中行显示心形、未收藏行无、`L` 在队列浮层解析并切换收藏后标记即时更新；未就绪时输出与原行为字节一致；窄宽度不超宽。
- 刷新 golden/README；全套门禁；`openspec validate --all --strict`。
