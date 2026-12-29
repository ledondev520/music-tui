## Context

`cursor.BlinkCmd` 用 `m.BlinkSpeed` 作为 `context.WithTimeout`，默认 530ms；测试只是为了拿到真实的 `cursor.BlinkMsg` 类型消息。

## Decisions

- 在每个用例的输入框上设置极短 `BlinkSpeed`，不改动 Bubbles 全局默认值，也不绕过 `Focus()` 的真实命令链。
