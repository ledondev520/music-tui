# Changelog

本文件遵循 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/) 格式，版本号遵循 [Semantic Versioning](https://semver.org/lang/zh-CN/)。

## [Unreleased]

### Added

- 「添加到歌单」浮层支持 `g` / `G` 跳到首尾与 `PgDn / Ctrl+D`、`PgUp / Ctrl+U` 按可见正文高度整页翻页，与其它列表导航一致。
- 修复帮助与信息浮层整页滚动步长大于实际可见正文行数（可能跳过一行）的问题，现按各浮层实际 hint 行数计算可见正文高度。
- 修复切换界面语言后当前曲目列表选中行跑马灯文本仍显示旧语言未知艺术家文案的问题，现立即按当前视图刷新 Local 选中行或歌单选中曲目文本。
- 分组视图（Albums / Artists）现已绑定 `i` 查看选中分组第一首曲目的信息浮层，与只读分组动作语义一致，并同步更新键位规格、帮助浮层与 README。
- 修复曲目信息浮层优先显示正在播放曲目而非当前视图选中曲目的问题：Local 列表、歌单曲目层级与分组视图现展示各自选中曲目的元数据，仅在无选中曲目时回退到正在播放曲目。
- 修复设置编辑态重扫成功后浏览态仍显示带前后空白的目录或选项原始输入的问题，现重扫成功后把两个文本输入框规范化为当前生效值。
- 修复设置面板提交带前后空白的 p2chip 选项或目录输入后浏览态仍显示原始输入的问题，现提交后输入框规范化为当前生效值。
- 修复 Artists 分组视图未标签曲目分组标题固定显示英文 `Unknown Artist` 的问题，现随界面语言本地化为「未知艺术家」。
- 扫描进行中再次触发 `global.reload` 时保持忽略并重新显示扫描中状态提示，避免按键无反馈。
- 补充规格与回归测试：当前播放曲目被搜索或格式偏好隐藏时，按 Enter 播放光标选中曲目而不是进入全屏。
- 修复歌词包含超长行时装饰横线宽度变负、当前播放行或浏览游标行布局错位或溢出的问题，现将装饰槽宽夹紧到面板可用宽度。
- 修复在歌单曲目层级切换格式偏好时选中行跑马灯文本被 Local 光标曲目覆盖的问题，现按当前视图刷新对应选中行文本。
- 修复从歌单列表打开歌单时在加载完成前仍显示上一个歌单缓存曲目与选中行文本的问题。
- 修复分组视图（Albums / Artists）左侧图标列使用固定 2 列宽度导致 Emoji 图标集（💿、🎤）下每行溢出面板内宽、右侧计数列错位的问题，现按图标实际显示宽度排版。
- 修复曲库扫描将内嵌歌词误写入曲目注释字段的问题：注释字段现读取音频标签的真实注释（ID3 COMM / Vorbis COMMENT），内嵌歌词仍由歌词加载路径独立读取。
- 修复设置面板取消文本字段编辑、目录校验失败、空目录提交或编辑态 `Ctrl+R` 重扫无效目录后输入框仍显示被放弃内容的问题，现恢复为当前生效配置。
- 曲库重扫完成后自动刷新歌单列表计数与当前打开歌单的曲目列表，避免停留在歌单视图时仍显示已移出曲库的曲目与旧计数。
- 曲库同步清理消失曲目时同步删除其持久化的歌词偏移设置键，避免 `settings` 表长期积累指向不存在曲目的孤儿偏移记录。
- 修复歌单移除撤销在切换歌单后仍把曲目恢复到原歌单的问题：撤销记录按来源歌单隔离，跨歌单触发 `u` 不再修改任何歌单并提示撤销已过期。
- 歌单列表在创建时间相同时按插入顺序稳定排序，避免同秒创建或时间戳相等的歌单在多次加载间顺序漂移。
- 修复歌单列表选中行跑马灯宽度使用硬编码 8 列而非缓存计数列宽的问题，计数列较宽时跑马灯与渲染中间列宽度保持一致。
- 恢复持久化的按曲目歌词偏移时将其夹紧到 ±30 秒，避免外部修改或异常数据导致偏移越界。
- 无封面曲目的封面占位框字形改为跟随图标集设置（Nerd Font / Emoji / Plain），并在切换图标集时使已缓存的封面占位框重新渲染。
- 帮助浮层与曲目信息浮层支持 `PgDn / Ctrl+D` 与 `PgUp / Ctrl+U` 按可见正文高度整页滚动，与队列浮层一致。
- 修复「添加到歌单」确认提示未设置过期时间而一直残留在状态栏的问题，现按标准 2 秒自动清除。
- 修复状态栏过长状态消息被截断时显示双重省略号（`……`）的问题，现只追加一次省略号。
- 全屏歌词浏览游标标记与歌单「已在歌单中」标记改为跟随图标集设置（Nerd Font / Emoji / Plain）渲染，并在浏览游标行中按图标实际宽度排版。
- 修复随机播放模式从歌单开始播放后仍沿用旧 Local 洗牌顺序的问题：歌单替换可见列表后失效随机序列，下一首按歌单曲目重建。
- 歌单列表层支持 `PgDn / Ctrl+D` 与 `PgUp / Ctrl+U` 按视口翻页，与曲目列表、分组视图和队列浮层一致。
- 修复带 UTF-8 BOM 的 LRC/SRT 歌词文件首行/首块时间戳与文本被丢弃的问题，解析器现在忽略开头的 BOM。
- 统一内存排序与 SQLite 排序键：缺标签曲目按空串、大小写折叠仅限 ASCII，两端顺序在所有输入下保持一致。
- 修复曲库重扫将「仍存在但被搜索/格式偏好隐藏」的当前播放曲目误判为已移除并中断播放的问题。
- 迷你播放器当前歌词行超宽时按面板宽度截断，避免长歌词撑破右侧面板布局。
- 歌单重命名输入态锁定打开时的目标歌单，输入期间列表刷新或光标变化后仍重命名原歌单。
- 删除歌单确认浮层锁定打开时的目标歌单，列表刷新或光标变化后仍显示并删除原目标。
- 分组视图（Albums / Artists）支持 `PgDn / Ctrl+D` 与 `PgUp / Ctrl+U` 按视口翻页，与曲目列表和队列浮层一致。
- 启动会话恢复时对越界的播放模式与 Lo-Fi 档位夹紧回退，避免状态栏出现未定义枚举或异常档位标记。
- 8-bit 淡入淡出切换失败时保持原曲继续播放、释放忙碌状态并显示本地化错误；`CrossfadeToSource` 先打开新流成功后再淡出切换。
- 修复选择无法打开/解码的曲目时打断当前正在播放曲目的问题：先打开新流成功后再停止旧流。
- 停止播放、顺序模式自然结束或当前曲目被移除时同步重置 8-bit 芯片状态并忽略在途转换结果，避免停止后旧转换重新启动播放。
- 修复「添加到歌单」浮层在歌单延迟加载后列表为空的问题，并锁定打开浮层时选中的曲目作为添加目标。
- 修复静音状态下切换 8-bit 模式（淡入淡出到转换版本/原曲）后音频重新变为可听的问题：新流的静音标志与当前音量同步。
- 修复过期歌词请求结果污染当前状态：歌词请求携带世代号，状态重置时取消在途请求并丢弃旧响应，避免旧错误提前结束加载或清空已加载歌词。
- 修复切歌后旧曲目的 8-bit 转换/淡入淡出结果覆盖新曲目 chip 状态的问题：chip 操作携带世代号，`Update` 丢弃过期消息。
- 切换格式偏好后立即同步 Local 列表光标行的滚动文本，并在歌单「添加曲目」面板打开时按新偏好重建结果列表。
- 运行期切换语言时同步刷新缓存了本地化文本的显示状态：播放区未知艺术家滚动文本、歌单列表选中行（收藏歌单名）与曲目数列宽，并补齐空状态安全处理。
- 新增 `internal/store` XDG 目录解析（显式环境变量/默认 home 回退与目录创建）、`TrackID`、`TrackMtime`、`SetSettings` 批量往返与 `Open` 错误路径单测。
- 持久化本地曲库列表光标（`local_cursor`）：退出保存，启动恢复并夹紧；可见的会话曲目仍优先定位。
- 新增歌词解析器边界测试：LRC/SRT 时间戳、仅元数据/空文件、畸形 HTML/括号、损坏与未过期负缓存、有效 ID3 无 USLT，以及 lrclib instrumental/非 2xx/搜索跳过分支。
- 队列面板支持 `PgDn / Ctrl+D` 与 `PgUp / Ctrl+U` 按可见高度翻页，与曲库列表翻页键一致。
- GitHub Issue 表单与 Pull Request 模板（`.github/ISSUE_TEMPLATE/`、`.github/pull_request_template.md`）。
- 命令行入口支持 `--version`/`-v` 输出版本号与 `--help`/`-h` 输出用法；构建时注入版本（本地默认 `dev`）。
- 集中式键位注册表、上下文栈解析与四层键位提示；帮助浮层、状态栏/footer 与 README 键位表由注册表生成。
- OpenSpec baseline 规格补齐：曲库摄入、播放控制、音频效果、歌词来源链、设置与会话恢复。
- 渲染 golden 测试与 10k 曲库基准，锁定行为并暴露热路径回归。
- `internal/library`、`internal/store` 的关键路径单测。
- 新增 `wrapText`、格式偏好/图标集/面板模式往返、时长/进度/可视窗口与颜色工具单测（tui 覆盖率 78.1% → 79.9%）。
- 新增封面缓存懒加载/坏图回退与歌词 Provider 链构造单测。
- 新增 `App.Update` 消息分支单测：曲库同步、播放结果、歌词、歌单、收藏、队列播放、tick 与 chip 状态（tui 覆盖率 73.3% → 78.1%）。
- 新增歌单曲目命令（移动/插入/移除）往返、nil store 与歌单键位入口单测。
- 新增分组视图导航/收藏、帮助与信息浮层、设置开关、Tab 切换、歌单列表动作、渲染缓存辅助与浏览游标行单测（tui 覆盖率 69.2% → 73.3%）。
- 新增封面渲染（PNG/JPEG/GIF、尺寸边界）与右侧歌词面板、纯文本歌词滚动单测（tui 覆盖率 66.5% → 69.2%）。
- 新增 `internal/tui` 键位处理单测：设置面板导航/切换/提交、全屏歌词浏览、搜索动作、歌单命名输入、内联添加面板、队列入队与跑马灯推进（tui 覆盖率 61.1% → 66.5%）。
- `cmd/genkeys` 替换逻辑抽取为 `replaceGeneratedBlock` 并补充单测（覆盖率 0% → 全覆盖），支持 `-readme` 指定目标文件。
- 合成 PCM WAV 夹具覆盖 `ParseTrackWithCover` 时长读取与 `LocalSource.Open` 成功解码路径（library 85.0%→88.2%，audio 44.5%→45.2%）。
- `internal/library` ID3v2 标签/APIC 封面缓存成功路径与 `internal/lyrics` USLT 内嵌歌词回读测试（覆盖率 72.7%→85.0%、78.8%→83.2%）。
- `cmd/music-tui` 会话恢复解析与默认音乐目录单测（覆盖率 32% → 58%）。
- 补齐其余 nil-player 守卫：`cmdQuit`/`cmdPlayTrackValue`/`cmdRestoreSession`/`cmdSeek`/`cmdSeekAndResume`/`cmdToggleChip` 与 `chip8DoneMsg` 无 player 时安全降级。
- `internal/audio` Player 空闲状态迁移、音量/预设边界与源打开失败路径单测（覆盖率 18% → 44.5%）。
- `internal/audio` 无设备依赖的纯逻辑与 `LocalSource.Open` 错误路径单测（覆盖率 0.7% → 18%）。
- `internal/tui` 歌单命令（创建/加载/重命名/删除）、nil store 分支与 chip8 缓存键单测。
- MIT `LICENSE`、CI 工作流、`Makefile`、`CONTRIBUTING.md`。
- 歌单曲目排序索引与曲库排序表达式索引。
- 扫描取消与防重入。

### Changed

- 补充 `SessionState.Volume` 注释，说明 `-1` 未保存哨兵与 `0` 静音语义。
- `NewApp` 拆分出 `applyGlobalPrefs`、`restorePreferences` 与 `seedLibraryTracks`，持久化偏好恢复与曲目预置逻辑可单测。
- 新增全局 `playback.mute`（`M` 键）静音/恢复上次音量；静音前为 0 时恢复默认 1.0。
- `strWidth` 增加纯可打印 ASCII 快速路径（控制字符/非 ASCII 回退 `ansi.StringWidth`），消除高频宽度计算的 ANSI 状态机与 grapheme 遍历开销。
- lossless-first 格式过滤改为每曲目一次 dedup key 计算与 bool 标记输出；10k ApplyFilter 分配 80,070 → 40,071。
- 搜索匹配改为无分配的 ASCII 大小写折叠路径（`containsFold`），非 ASCII 回退到原实现；10k 曲库 Title 搜索分配从 10,001 次降到 1 次。
- `truncate` 渲染辅助改为基于 `ansi.Truncate`（grapheme/ANSI 感知），替换逐 rune 宽度计算。
- `--version` 在未注入版本时回退读取 Go 模块构建信息（支持 `go install ...@vX.Y.Z`），仍无则显示 `dev`；`.gitignore` 的二进制规则改为仅匹配仓库根，补回并跟踪 `cmd/music-tui/main_test.go`。
- **BREAKING** 快捷键重排：`1`/`2`/`3` 直达浏览层级，`4` 打开队列，`e`/`E` 入队，`N` 新建歌单，`F2` 重命名，`n` 全局下一曲，`L` 作用于选中曲目；旧键 `v`、`Q`、`z` 等解绑。
- 文档按单一来源重整：行为契约归 `openspec/specs/`，结构不变量归 `ARCHITECTURE.md`，门禁归 `CONTRIBUTING.md`，流程规则写入 `openspec/config.yaml`。
- 过滤、队列查找、歌词布局与渲染分配优化，输出保持不变。
- 曲库同步改为单事务 prepared upsert，分批提交。
- i18n 与图标集全局状态改为原子快照。
- 扫描与持久化错误不再静默丢弃。
- 超大文件按职责拆分，`App` 状态组拆出 `OverlayState`。

### Removed

- 删除无调用者且语义已过时的 `library.MatchesQuery`。
- 移除未在文档、构建或 CI 中引用的 `cmd/playtest` 临时命令。
- **BREAKING**：删除运行时未使用的 `internal/provider`、`internal/provider/local` 包，以及 `library.ScanDir`、`audio.Player.PlayAt`、`store.Store.DeleteTrack`、`TrackListContext.ExtraHints`。仓库以应用形式发布，不承诺外部导入兼容。

### Fixed

- 设置面板切换语言时同步刷新歌单命名输入框与添加曲目面板的占位符（重命名流程使用重命名提示）。
- 会话恢复保留静音状态：`loadSession` 用 `-1` 哨兵区分未保存音量，重启时 `volume=0` 恢复为静音而不是 1.0。
- 设置面板 p2chip 选项编辑态按 `Ctrl+R` 重扫时先保存并持久化当前输入（值变化时清空 8-bit 缓存），与规格一致。
- 应用退出时取消在途 8-bit 转换（`chipCtx`/`chipCancel`），`p2chip` 失败或被取消时删除半成品输出文件。
- 8-bit 转换缓存文件名纳入 p2chip 选项（`chip8CacheKey(path, opts)`），不同参数产物不再互相覆盖。
- 媒体停止（F8）、顺序播放结束与当前曲目被移除时统一调用 `clearLyricsState()` 清除歌词行、高亮、浏览游标与收藏标记，停止后不再残留上一首歌词状态；`syncMarquees` 对未初始化的跑马灯空指针安全。
- 曲库同步完成后刷新打开的添加曲目面板结果并夹紧光标，面板渲染与切换加入前校验结果下标，修复曲库缩小/顺序变化后越界 panic 或作用错误曲目。
- 歌单撤销移除改为按显示下标插入并重写 `position` 为连续 `0..n`，多次移除留下位置空洞后撤销仍恢复到原顺序。
- `NewApp` / `WithProgram` 对 nil player 执行守卫，无音频设备或离屏构造时不再 panic；新增 `NewApp` 启动装配单测（偏好、会话、Favorites、临时目录、空库提示）。
- 数据库曲库排序与内存排序对齐：年份按前 4 位整数解析（`YYYY-MM-DD` 与非法年份排最后）、曲目编号 trim 后取数字部分；新增迁移 v4 重建 `idx_tracks_order`。
- 启动恢复歌单曲目层级时按保存的歌单 ID 定位并同步列表光标，光标与保存 ID 不一致不再加载错误歌单；歌单已删除时回退列表层并夹紧光标。
- 设置面板编辑态 `Ctrl+R` 重扫先校验目录再更新内存与持久化目录，无效路径不再污染当前音乐目录；空输入沿用当前目录而非占位符。
- 曲库同步在音乐根目录不存在、不是目录或遍历出错时不再执行缺失曲目清理，避免目录暂时不可用时误删曲库与歌单引用。
- `playback.next` 在当前曲目不在过滤列表（被搜索或格式偏好隐藏）或尚未播放时从列表首项继续：顺序模式不再跳过首项或误判列表结束，随机模式从洗牌序列首项开始。
- `scanDoneMsg` 在当前曲目被移除时改用 `stopPlayer()`，修复无 player 时 panic。
- `cmdLoadLyrics` 与 `playResultMsg` 对 nil `netCancel`/`provider` 守卫；未构造 Provider 链的测试/离屏 App 收到播放结果不再 panic。
- 数据库曲库排序与内存排序对齐：新增迁移 v3 重建 `idx_tracks_order`，缺失年份与缺失/无效曲目编号排在已知值之后，查询仍走索引无临时排序。
- 歌单计数与 `GetPlaylistTracks` 口径对齐（仅统计曲库仍存在的曲目）；`PruneMissing` 同步清理孤儿 `playlist_tracks` 引用。
- 歌单追加曲目改为使用 `MAX(position)+1`，修复移除曲目后以曲目数作为 position 造成的重复位置与顺序不稳定。
- 设置面板浏览态截断音乐目录时改用显示宽度感知的左侧省略（`ansi.TruncateLeft`），不再按字节切片切断中文/emoji 导致乱码或非法 UTF-8。

- 为 `saveSession`、`adjustVolume`、`cmdTogglePause` 与媒体停止动作补 nil player 守卫，避免测试/离屏路径 panic。
- 歌词缓存写入改用唯一临时文件 + rename，避免并发写同一 key 时临时文件互相覆盖导致缓存损坏。
- 在线歌词请求的 User-Agent 修正为 `music-tui (https://github.com/lonsty/music-tui)`；README 补充歌词来源、缓存与偏移说明。
- 移除 `internal/audio` 测试中硬编码的个人本机音频路径；未设置 `MUSIC_TUI_TEST_MP3` 时直接跳过，README 补充该环境变量说明。
- 修正 README 功能表、依赖列表与数据存储表与实现不一致的过时描述。
- 修复 `applyFormatPreference` 在 lossless-only / MP3-only 偏好下原地过滤、污染曲库顺序的问题。
- 修复 `tea.Cmd` 闭包直接写 `App` 字段导致的数据竞争。
- 修复 `internal/audio` 测试硬编码本机路径、无音频设备时 panic 的问题。
- 修复 `TestConsistencySpecActionIDs` 指向已归档变更目录导致的测试失败，改为校验 `openspec/specs/*/spec.md` 的已知 capability 与动作前缀。
- 修正 `library-ingestion` 与 `playback-control` 两处与实现不符的规格措辞；`CONTRIBUTING.md` 补回手动构建命令、OpenSpec 校验与网络/安全门禁。
