# Design

- 只为 player 调用点加 nil 守卫，不引入接口抽象。
- `saveSession` 的 nil 分支保留其它设置写入（volume/playMode/retro 等）与 `last_track_id`，跳过 `last_position_ms`（与 `pos==0` 且 stopped 的现有跳过逻辑一致）。
- `actionMediaStop`：nil 时仅 `a.currentTrack = nil` 并保存 session。
