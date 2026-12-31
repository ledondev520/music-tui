# Proposal: 搜索与添加曲目输入框支持跳转结果首尾

## Why

曲库、歌单、歌单列表、队列、最近播放与最常播放的搜索输入框，以及歌单「添加曲目」面板的输入框，都支持上下键与 `PgDn/PgUp` 移动结果光标，却无法一键跳到结果首尾：列表视图的 `g`/`G` 在输入框中会成为普通字符，`home`/`end`、`ctrl+a/e` 被文本输入框用于光标编辑。结果集很长时用户只能反复翻页（`fzf` 等成熟工具提供 `Ctrl+Home/End` 一类直达按键）。

## What Changes

- 在 `input.search` 与 `input.add_tracks` 作用域为 `nav.top` / `nav.bottom` 增加不与 bubbles textinput 默认键位冲突的绑定：`ctrl+g` 跳到结果首行、`ctrl+o` 跳到结果末行（`ctrl+a/e/f/b/h/d/k/u/w/n/p/b` 已被文本编辑占用，`ctrl+s/q/z/i/m/r/c` 被终端流控、保留或全局占用）。
- 在以下处理函数补齐 `actionNavTop` / `actionNavBottom` 分支（结果为空时无操作，非空时分别设光标到 0 与末行并刷新可见性 / 滚动文本）：本地与歌单曲目搜索（`handleSearchAction`、`handlePlaylistSearchAction`）、歌单列表搜索（`handlePlaylistListSearchAction`）、队列搜索（`handleQueueSearchAction`）、最近播放搜索（`handleRecentSearchAction`）、最常播放搜索（`handleTopPlayedSearchAction`）与添加曲目面板（`handleAddTracksAction`）。
- 帮助与 README 生成的键位表（如 scope 覆盖）同步。
- 测试覆盖每个输入作用域的 `ctrl+g`/`ctrl+o` 解析与结果光标移动（含空结果无操作）。

## Capabilities

- `keybinding-system`: 新增输入框中跳到结果首尾的键位绑定。

## Impact

- 受影响代码：`internal/tui/keymap.go`、`internal/tui/keys_search.go`、`internal/tui/top_played.go`、`internal/tui/keys_playlist.go`、相关测试。

## Non-Goals

- 不改动文本输入光标移动键。
- 不为设置编辑等其他输入作用域增加结果导航。
