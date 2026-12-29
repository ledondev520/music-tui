Why: 扫描进度回报由 cmdSyncLibrary 的 onProgress 经 scanSend 钩子节流发送，但现有测试只覆盖 Update 对 scanProgressMsg 的处理与状态栏渲染，没有验证同步命令本身在真实目录扫描中会发送进度并在结束时报告总数。

What Changes: 新增测试验证 cmdSyncLibrary 对含音频文件目录扫描时通过 scanSend 发送进度消息、最后一条进度覆盖总数，并验证未接线时有进度回调也安全。

Capabilities: 无行为变更，仅补测试。

Impact: 仅新增 internal/tui/actions_sync_test.go。

Non-Goals: 不修改生产代码与规格。
