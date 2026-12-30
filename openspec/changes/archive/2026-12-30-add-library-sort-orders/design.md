# Design

## 排序模型

- `library.SortOrder`（int）枚举：`SortArtistAlbum`（0，默认）、`SortTitle`、`SortAlbum`、`SortYear`、`SortDuration`、`SortFormat`，`SortOrderCount` 为哨兵。
- `library.SortTracks(tracks []Track, order SortOrder)` 原地稳定排序：
  - 每种顺序的主比较键不同，主键相等时回退到现有 `sortKeyCompare`，保证结果唯一确定。
  - 标题：`foldASCII(DisplayTitle)`；专辑：`foldASCII(Album)` 后 `AlbumArtist/Artist`；年份：`normaliseYear` 降序、缺失年份排最后；时长：`Duration` 升序；格式：`QualityOf(Format)` 降序，同分按默认顺序。
  - `SortByArtistAlbum` 保留为 `SortTracks(tracks, SortArtistAlbum)` 的兼容入口，旧测试与调用方不变。
- 排序只作用于 `a.tracks`（本地曲库全量切片）。过滤列表 `filteredIdxs` 保存位置索引，因此排序后必须重建 `trackPosByID` 并重新 `applyFilter()`；分组缓存按轨道输入顺序构建，标记 `groupsDirty` 后懒重建。
- 选中的曲目：切换前记录 `cursorTrack().ID`，重建过滤后把 `cursorPos` 定位到该 ID，若被格式偏好隐藏则夹紧到有效范围。

## 持久化与启动

- 设置键 `store.KeySortOrder`；`formatPrefKey/parseFormatPref` 模式新增 `sortOrderKey/parseSortOrder`。
- `restoredPrefs.sortOrder` 在 `restorePreferences` 读取，`NewApp` 写入 `LibraryState.sortOrder`；`seedLibraryTracks` 用 `SortTracks(tracks, a.sortOrder)` 取代固定排序。
- `scanDoneMsg` 重新拿到 DB 轨道后按当前 `sortOrder` 排序再重建索引；`saveSession` 不必写（设置项在切换时立即持久化，与格式偏好一致）。

## 交互与键位

- 动作 `actionCycleSort ActionID = "library.cycle_sort"`，`o` 键，组 `groupView`，rank 介于视图切换与全屏之间；作用域 `scopeLocalTracks`、`scopeLocalGroups`、`scopeGroup`（歌单与浮层不生效）。
- `handleSharedTrackListAction` 增加 `case actionCycleSort: return a.cycleSortOrder()`；分组层未处理动作会落入同一函数，因此分组视图同样生效。歌单曲目上下文虽然复用该函数，但动作未注册到歌单作用域，不会被触发。
- 状态栏提示复用现有 2 秒 transient 机制：`sort_status` 模板（"Sort: %s" / "排序：%s"），名称键 `sort_artist_album` / `sort_title` / `sort_album` / `sort_year` / `sort_duration` / `sort_format`。

## 文档职责

- 行为契约写 `openspec/specs/library-browsing` 与 `keybinding-system`。
- `README.md` 功能表「排序」行更新为说明 `o` 键循环，键位表由 `go generate ./...` 回填；帮助浮层与彩色 profile 快照按注册表刷新。
