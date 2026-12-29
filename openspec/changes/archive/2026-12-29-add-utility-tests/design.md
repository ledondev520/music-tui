## Context

这些函数均为纯函数，无全局状态（`formatPrefLabel` 与 `iconSetDisplayLabel` 依赖 `T()` 当前语言，在测试中固定语言并恢复）。

## Goals / Non-Goals

- Goals：边界值、回退值、往返一致性。
- Non-Goals：不做性能断言（已有 benchmark）。

## Decisions

- `wrapText` 断言直接检查拼接结果（去掉被 trim 的空格）与原文本的非空白字符序列一致且每行宽度 ≤ maxW；不锁死具体断点位置以外的细节。
- `parseFormatPref` 与 `formatPrefKey` 做往返或未知值回退 `formatPrefAll`。
- 颜色工具：`parseHexStop` 对非法输入返回白色且不 panic；`interpolateStops` 在 t=0/1 返回端点；`clampU8` 越界钳制。

## Risks / Trade-offs

- 低风险：仅新增测试。
