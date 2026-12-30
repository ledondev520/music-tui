# Proposal: settings-right-panel

## Why

右侧播放器面板的折叠状态（`\`）与模式（`l`）只能靠快捷键切换，且没有在设置面板中展示或恢复默认；用户若忘记了键位，无法在设置里查看当前状态或切换。成熟播放器（cmus、MusicBee、ncmpcpp）都会把面板显示偏好放进设置入口。本轮在设置面板新增「界面 / Interface」分区：显示右面板模式（播放器/歌词）、是否折叠右面板，并可回车切换，改动即时生效并持久化（与 `\`、`l` 复用同一持久化键）。

## What Changes

- 设置面板新增两个开关字段：`settingsFieldRightPaneMode`（右面板模式：播放器 / 歌词）与 `settingsFieldCollapsed`（折叠右面板：开 / 关），位于新增的「界面 / Interface」分区末尾（在所有字段循环顺序中可导航）。
- 回车切换：模式字段在播放器与歌词面板之间切换（等价 `l` 仅在右面板可见时行为一致；设置面板场景直接切换并持久化 `right_panel_mode`），折叠字段切换 `rightCollapsed` 并持久化 `right_collapsed`；不自动重排布局，改变在关闭设置后按既有渲染规则生效（`showMiniPlayer()` 读取 `rightCollapsed`）。
- 中英文案：`settings_section_ui`、`settings_right_mode_label`、`settings_right_mode_player` / `settings_right_mode_lyrics`、`settings_collapsed_label`、`settings_collapsed_on` / `settings_collapsed_off`；帮助/README 设置分区标题相应更新（若生成）。
- 规格：`settings-session` 修改「设置面板字段」与「设置面板键盘行为」补充新字段。
- README 设置面板行补充说明；CHANGELOG；golden 更新。

### Non-Goals

- 不改变 `l`/`\` 的全局键位与 `showMiniPlayer` 宽度阈值。
- 不新增其他设置项（音量、主题等）。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- `settings-session`: 设置面板字段与键盘行为扩展。

## Impact

- `internal/tui/model.go`: `settingsField` 枚举、`settingsRow*`、`settingsBodyPlan`、`settingsFieldRows`。
- `internal/tui/keys_settings.go`: `settingsActivateField` 分支；`render_overlays.go`: `renderSettingsOverlay` 新分区渲染。
- `internal/tui/i18n.go`、`README.md`、golden、`settings_right_panel_test.go`、`phase5_test.go`（字段计划测试）、`settings_row_test.go`。
