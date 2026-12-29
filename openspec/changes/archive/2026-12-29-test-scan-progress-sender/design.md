决策: 在临时目录写入两个占位 .mp3 文件并设置 XDG_CACHE_HOME 到临时目录，避免写用户缓存；通过 scanSend 记录消息并断言最后一条为 scanProgressMsg{done:2,total:2}。

备选方案: 直接测试 store.SyncDir 回调，已有 TestSyncDirProgress，本次补的是 cmdSyncLibrary 的接线。

取舍: 纯测试改动，无行为变更。
