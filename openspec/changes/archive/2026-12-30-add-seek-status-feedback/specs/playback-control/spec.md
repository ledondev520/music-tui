## MODIFIED Requirements

### Requirement: 进度跳转

触发 `playback.seek_back` / `playback.seek_forward` SHALL 分别将播放位置前后移动 5 秒；结果 SHALL 限制在 `[0, 时长]` 内；跳转执行后状态栏 SHALL 显示当前播放位置与总时长的瞬态提示（2 秒自动清除，本地化文案，格式 `mm:ss / mm:ss`）。

#### Scenario: 快进

- **WHEN** 曲目播放到 10 秒时触发 `playback.seek_forward`
- **THEN** 播放位置变为 15 秒

#### Scenario: 边界限制

- **WHEN** 曲目在 2 秒位置触发 `playback.seek_back`
- **THEN** 播放位置停在 0 秒而不报错

#### Scenario: 跳转后显示位置提示

- **WHEN** 曲目播放到 10 秒时用户触发 `playback.seek_forward`
- **THEN** 状态栏显示新位置与总时长的本地化瞬态提示
- **AND** 提示在 2 秒后自动清除

#### Scenario: 边界跳转仍显示提示

- **WHEN** 曲目已在结尾时用户触发 `playback.seek_forward`
- **THEN** 播放位置保持在结尾
- **AND** 状态栏仍显示当前位置提示
