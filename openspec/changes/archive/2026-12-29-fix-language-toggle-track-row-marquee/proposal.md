## Why

切换界面语言后，未选中曲目行每帧通过 `rowMidText` 实时渲染未知艺术家等本地化文案，但选中行使用缓存的跑马灯文本 `mqRow`。`refreshLocalizedUI` 刷新了播放区文本、歌单列表选中行与计数列宽，却没有刷新当前曲目列表选中行；因此选中缺少艺术家标签的曲目（Local 列表或歌单曲目层级）时，切换语言后选中行仍显示旧语言的未知艺术家文案，直到移动光标才更新。

## What Changes

- 运行期切换界面语言时同步刷新当前视图的曲目列表选中行缓存文本：歌单曲目层级刷新歌单选中曲目文本，其余视图刷新 Local 选中行文本。

## Capabilities

- `settings-session`（修改）

## Impact

- 仅影响 `internal/tui/keys_settings.go` 的本地化刷新与 `settings-session` 规格。

## Non-Goals

- 不改变播放区、歌单列表与计数列宽的既有本地化刷新。
