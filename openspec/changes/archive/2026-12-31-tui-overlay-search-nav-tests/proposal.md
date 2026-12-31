# Proposal: 补齐浮层搜索输入导航的测试

## Why

覆盖率报告显示 `handleQueueSearchAction` 29.4%、`handleRecentSearchAction` 28.6%、`handleTopPlayedSearchAction` 14.3%、`handlePlaylistSearchAction` 29.0%：浮层内搜索态的上下移动、首尾跳转、翻页、Enter 播放/入队与 Esc 取消过滤等行为缺乏直接测试，而规格 `library-browsing` / `playback-queue` / `playback-history` 对浮层搜索有明确要求（过滤保持、导航作用于过滤后视图、取消清空过滤）。若某分支（例如分页边界或搜索态下 `E` 下一首入队）回归，现有测试无法发现。

## What Changes

- `internal/tui/keys_search_nav_test.go`（新文件）新增四组测试，直接调用 `handleQueueSearchAction` / `handleRecentSearchAction` / `handleTopPlayedSearchAction` / `handlePlaylistSearchAction`：
  - 搜索态下 `nav.down` / `nav.up` / `nav.top` / `nav.bottom` 在过滤后的视图范围内移动光标并夹紧边界；
  - `nav.page_down` / `nav.page_up` 以 `overlayBodyAvail()` 步长翻页并夹紧到 `[0, viewLen-1]`；
  - 队列搜索态 `actionSearchPlay` 调用播放选中项路径、`actionSearchCancel` 清除过滤并回到队列浮层；最近播放搜索态 `actionQueueAppend` / `actionQueueInsert` 转交对应动作，`actionSearchPlay` 播放选中项；最常播放搜索态同理；
  - 歌单列表搜索态 `actionSearchPlay` 打开歌单、`actionSearchCancel` 清除过滤；未识别动作经 `forwardToInput` 处理不改变过滤。
- 无行为变化；`skip_specs: true`。

## Capabilities

无行为变化：仅补充测试。

## Impact

- 仅新增测试文件（必要时复用现有 testApp 辅助）。

## Non-Goals

- 不修改任何实现。
