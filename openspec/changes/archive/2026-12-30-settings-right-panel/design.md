# Design

## 字段与布局

- `settingsField` 追加 `settingsFieldRightMode`、`settingsFieldCollapsed`，`settingsFieldCount` 保持末位哨兵。
- `settingsRow` 追加 `settingsRowSectionUI`、`settingsRowRightMode`、`settingsRowCollapsed`；`settingsBodyPlan` 在图标分区之后追加空行、UI 分区标题、空行、右面板模式行、折叠行。
- `settingsFieldRows()` 映射新行；`settingsMoveNext`/`settingsMovePrev` 自动包含新字段；`ovlScrollRow` 仍由字段行驱动。

## 渲染

- 新分区使用现有 `sectionLabel(T("settings_section_ui"))`；每个开关行复用现有 `fieldLabel`/`fieldValue`/`buildFieldLine` 风格（字段名 + 值：`Player`/`Lyrics`、`On`/`Off`），激活高亮与既有字段一致；Ascii 输出纯文本。
- 值文案：`settings_right_mode_player` "Player" / "播放器"；`settings_right_mode_lyrics` "Lyrics" / "歌词"；`settings_collapsed_on` "On" / "开"；`settings_collapsed_off` "Off" / "关"。

## 行为

- `settingsActivateField`：`settingsFieldRightMode` 切换 `a.rightMode`（`rightPanelPlayer` ↔ `rightPanelLyrics`），`a.saveSetting(store.KeyRightPanelMode, rightPanelModeKey(a.rightMode))`；`settingsFieldCollapsed` 取反 `a.rightCollapsed`，保存 `KeyRightCollapsed`。两者都即时更新 `statusMsg`? 不需要（设置面板内值已变化）。

## 备选方案

- 仅在设置里显示只读状态：用户仍需记键位，价值低，否决。
- 把折叠开关做成新的全局动作：引入键位冲突，且设置入口已足够，否决。
