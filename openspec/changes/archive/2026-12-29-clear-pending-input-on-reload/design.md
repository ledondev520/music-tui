## 决策

`reloadLibrary` 在 `a.loading` 为真时继续返回 nil（不排队新扫描），同时把 `statusMsg` 设为 `reloading_library`（与进行中提示一致）并延长过期时间为零，避免按键无反馈。由于渲染在 `loading` 时本就显示扫描中状态栏，该设置保证退出 loading 前的状态消息一致。

## 备选方案

- 新增“正在扫描中”专用文案：需要新增两条翻译键，与现有 `reloading_library` 语义重复。

## 取舍

复用现有文案，补测试验证扫描中再次触发不启动新任务且状态消息非空。
