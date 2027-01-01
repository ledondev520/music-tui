## ADDED Requirements

### Requirement: 曲目列表头部总时长注记逐字节等价

曲目列表与歌单曲目头部在计数后显示的总时长注记 SHALL 与 `fmt.Sprintf(<模板>, formatQueueTotalDuration(<总时长>))` 逐字节相同：不足一小时显示 `mm:ss`，一小时及以上显示 `H:MM:SS`，零或负时长不显示注记；中英文模板与任意非单一 `%s` 占位模板 SHALL 回退到格式化路径并得到相同结果。

#### Scenario: 多种时长与语言一致

- **WHEN** 分别以 0、45 秒、3 分 5 秒、1 小时 2 分 3 秒与 100 小时的总时长调用直接写入路径与旧的模板格式化路径
- **THEN** 两者输出字符串与显示宽度完全相同
- **AND** 模板不含单一 `%s` 时仍得到与 `fmt.Sprintf` 相同的结果
