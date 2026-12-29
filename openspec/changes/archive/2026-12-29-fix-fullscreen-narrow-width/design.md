决策: 在 fullPlayerOuterW 基础上夹紧全屏左右面板宽度：当 W 小于 fullPlayerOuterW+最小歌词面板宽度时，按比例缩小或不渲染过窄歌词面板？最小改动：保证 fullLyricsOuterW 至少 1 列，同时 fullPlayerOuterW 不超过 W-1，并让 fullLyricsW 下限保护为 1；渲染时风格 Width 使用非负值。

备选方案: 窄屏只显示左侧播放器并隐藏歌词面板，需要改动 renderFullscreen 的 JoinHorizontal 分支。

取舍: 保证宽度为正，避免负值/越界。
