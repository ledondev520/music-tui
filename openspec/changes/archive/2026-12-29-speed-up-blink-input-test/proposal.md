## Why

`TestBlinkMsgReachesEveryTextInput` 的 5 个子用例各自等待默认 530ms 光标闪烁间隔，单测耗时约 2.66 秒，是整套测试里最慢的用例。仅测试实现调整，不改生产行为。

## What Changes

- 测试构造输入框时把 `Cursor.BlinkSpeed` 设为 1ms，保留真实 `Focus -> BlinkCmd -> cursor.BlinkMsg -> Update` 链路，耗时从 2.66s 降到约 0.01s。
