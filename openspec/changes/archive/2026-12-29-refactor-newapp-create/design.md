## Context

`NewApp` 顶层流程：
1. 读 sess.Chip8Options；
2. 无条件读 `KeyLanguage` → `SetLang(LangZH)`（非 ZH 不做任何事，即保持当前全局语言，这是既有语义，必须保持）；
3. 读 `KeyFormatPreference`（空 → 零值 formatPrefAll）；
4. 读 `KeyRightCollapsed` / `KeyRightPanelMode`；
5. 读 `KeyIconSet` → `setIconSet(parseIconSet(v))`；
6. 读 `KeyLastActiveTab`，合法整型且在 `[0,tabCount)` 才生效，否则 tabLocal；
7. 仅当 initialTab == tabPlaylist 且 st != nil 时读 `KeyPlaylistDepth` / `KeyPlaylistCursor` / `KeyPlaylistTrackCursor` / `KeyPlaylistID`；`depth == "tracks"` 时 listCursor 与 trackCursor 都解析，否则只解析 listCursor 并置 depth=playlistDepthList。

## Goals / Non-Goals

- Goals：把读取逻辑变成纯函数便于穷举分支；不改变任何默认值/回退/顺序。
- Non-Goals：不拆 `NewApp` 的 UI 子模型构造（textinput/marquee/progress/tmpdir）与 lyric provider 构建；不改变 `NewApp` 签名。

## Decisions

- `restoredPrefs` 结构体保存 tab/depth/cursor/playlistID + formatPref/rightCollapsed/rightMode，避免 8 个返回值。
- `restorePreferences` 返回 `restoredPrefs`，并对 `st == nil` 返回零值（tabLocal、depth=playlistDepthList（0 值）、cursors 0）。
  注意：原代码在 `st == nil` 时 `initialDepth` 为 0 即 playlistDepthList，一致。
- 语言、图标集、语言设置仍是全局副作用：保留在 `NewApp` 中调用 `applyGlobalPrefs(st)`（只读语言/图标集），核心 `restorePreferences` 不产生全局副作用，便于测试重复调用。
  实际上原逻辑读取顺序是先 lang、再 formatPref、再 rightCollapsed/rightMode、再 iconSet、再 tab/playlist；拆成 `applyGlobalPrefs(st)`（lang + icon set）与 `restorePreferences(st)`（纯解析）后 `NewApp` 里按原顺序调用——因为这几个调用之间无依赖，顺序不影响结果。
- `seedLibraryTracks` 负责原 `if len(tracks) > 0` 分支：Sort、tracks、rebuildTrackPos、groupsDirty、applyFilter、rebuildShuffleIDs、按 sess.LastTrackID 预置 currentTrack/cursor/marquees、无 currentTrack 时 syncRowMarquee；空曲目时设置 `statusMsg = T("no_tracks_hint")`。
  但 `NewApp` 里 `statusMsg` 在空曲目时设置，其他场景 `NewApp` 不设置 statusMsg —— 保持一致。

## Risks / Trade-offs

- `restorePreferences` 读取 DB 失败时原代码用 `_` 忽略错误并回退默认；保持。
- 语言恢复依赖全局 `SetLang`，若测试调用 `restorePreferences` 不会触碰全局语言，避免测试间污染；但需要单独测 `applyGlobalPrefs`。
