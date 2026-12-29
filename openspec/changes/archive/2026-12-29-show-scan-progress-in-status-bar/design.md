## 决策

`App` 增加一个 `scanSend func(tea.Msg)` 字段，由 `WithProgram` 设为 `p.Send`（无程序时保持 nil，测试安全）。`cmdSyncLibrary` 在 `onProgress` 中记录上次发送时间与计数，按时间间隔（200ms）或完成时向界面发送 `scanProgressMsg{done,total}`，避免逐文件消息风暴。`Update` 接收后记录 `scanDone/scanTotal` 并在 `scanDoneMsg` 中清零；状态栏加载态在总数大于 0 时显示本地化计数文案，否则保持原静态文案。

## 备选方案

- 每个文件都 Send 一次：大曲库会产生大量消息与重绘。
- 在 `App` 上保存进度并由 `SyncDir` 直接写字段：跨 goroutine 数据竞争。

## 取舍

通过节流的 tea 消息回报，线程安全且开销可控。
