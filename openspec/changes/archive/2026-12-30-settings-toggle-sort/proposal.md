# Proposal: settings-toggle-sort

## Why

本地曲库排序只能在曲目列表按 `o` 循环切换，设置面板（`,`) 已集中配置语言、格式偏好、图标集、右面板等，却缺少曲库排序项；用户在设置面板无法直接看到当前排序方式或切换它。成熟播放器在设置中提供排序选项。

## What Changes

- 设置面板新增 Interface 分区的「曲库排序 / Library sort」字段：展示当前 `sortOrder` 的本地化名称，确认动作调用与 `o` 相同的排序切换逻辑（重排曲库、刷新过滤/分组、保持光标、持久化 `sort_order`、状态栏显示排序名称）。
- 字段位于右面板模式与折叠右面板之后；`settingsBodyPlan` / `settingsFieldRows` / 导航顺序 / 渲染同步更新。
- 规格：`settings-session` 的设置面板字段需求新增该字段与场景。

### Non-Goals

- 不改变 `o` 快捷键行为、歌曲排序算法或歌单排序；不修改版本号。

## Capabilities

- `settings-session`

## Impact

- `internal/tui/model.go`、`keys_settings.go`、`render_overlays.go`、`i18n.go`。
