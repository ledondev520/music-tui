## MODIFIED Requirements

### Requirement: 8-bit 转换失败处理

`p2chip` 缺失、超时、返回非零退出码或应用退出取消转换时，系统 SHALL 结束转换状态、终止后台 `p2chip` 进程并清理本次可能残留的半成品输出文件，在状态栏显示本地化错误，且 SHALL NOT 改变当前播放状态（应用退出时无需显示状态栏错误）。

#### Scenario: p2chip 不存在

- **WHEN** 系统未安装 `p2chip` 且用户触发 `playback.chip`
- **THEN** 状态栏显示转换失败错误
- **AND** 原曲继续播放

#### Scenario: 转换超时

- **WHEN** `p2chip` 进程超时
- **THEN** 转换被终止并显示错误
- **AND** 可再次触发转换

#### Scenario: 退出取消在途转换

- **WHEN** 8-bit 转换进行中应用退出
- **THEN** 后台 `p2chip` 进程被取消
- **AND** 本次转换的目标输出文件不残留

#### Scenario: 淡入淡出切换失败

- **WHEN** 8-bit 转换完成或命中缓存后开始淡入淡出切换，但目标文件无法打开
- **THEN** 当前原曲继续播放且播放状态不变
- **AND** 状态栏显示本地化错误，忙碌状态被释放以便再次触发
