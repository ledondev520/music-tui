## MODIFIED Requirements

### Requirement: Lo-Fi 档位

触发 `playback.lofi_down` SHALL 降低一档虚拟采样率（效果更重），触发 `playback.lofi_up` SHALL 提高一档；SHALL 提供 7 档（含关闭），范围限制在 0 到 6 档；档位 SHALL 持久化并在状态栏显示当前档位标记。每次档位切换后 SHALL 在状态栏显示当前档位标签的瞬态提示（2 秒自动清除，使用本地化文案）。

#### Scenario: 降低档位

- **WHEN** 当前为第 1 档时触发 `playback.lofi_down`
- **THEN** 切换到第 2 档且状态栏显示对应样率标记

#### Scenario: 边界

- **WHEN** 当前为最高档时继续触发 `playback.lofi_down`
- **THEN** 档位保持不变

#### Scenario: 关闭效果

- **WHEN** 当前为第 1 档时触发 `playback.lofi_up`
- **THEN** 回到关闭档且状态栏不再显示 Lo-Fi 标记

#### Scenario: 档位持久化

- **WHEN** 用户设置 Lo-Fi 档位后重启应用
- **THEN** 恢复为上次选择的档位

#### Scenario: 切换档位显示状态栏提示

- **WHEN** 用户触发 `playback.lofi_down` 或 `playback.lofi_up` 切换档位
- **THEN** 状态栏显示当前档位标签的本地化瞬态提示
