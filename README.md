# music-tui

终端音乐播放器，基于 Go + Bubble Tea，支持本地 MP3 / FLAC / WAV / OGG、SQLite 曲库持久化、歌词与芯片音乐风格转换。

A terminal music player built with Go and Bubble Tea. Plays local MP3, FLAC, WAV and OGG files, persists the library in SQLite, shows synced lyrics, and can convert tracks to chiptune style via [p2chip](https://github.com/lonsty/p2chip).

---

## 功能特性 / Features

| 功能 | 说明 |
|------|------|
| 多格式本地播放 | 支持 MP3 / FLAC / WAV / OGG；暂停、继续、上一曲/下一曲，切歌时自动播放；自动前进（`n` 或曲终）遇到无法打开的曲目时自动跳到下一首可播放曲目，队列中的坏条目被跳过丢弃 |
| 曲库持久化 | SQLite 存储曲目及完整标签（专辑艺术家、年份、曲目编号、流派等），启动无需重新扫描 |
| 排序 | 默认按专辑艺术家 → 年份 → 专辑 → 曲目编号排列；`o` 键循环切换标题 / 专辑 / 年份 / 时长 / 格式音质 / 最近添加排序并持久化 |
| 浏览视图 | 曲目 / 专辑 / 艺术家三种层级，支持下钻与返回；曲目列表与歌单曲目头部在计数后显示当前显示曲目的总时长；专辑 / 艺术家层级 `I`/`H` 整组入队、`P` 整组播放、`a` 整组加入歌单 |
| 格式偏好 | 全部 / 无损优先 / 仅无损 / 仅 MP3，偏好持久化 |
| 会话恢复 | 退出后再次打开自动恢复播放位置、音量、播放模式、Tab 与光标位置等 |
| 芯片音乐模式 | `b` 键调用 p2chip 将当前曲目转换为 8-bit 风格，1.2 秒淡入淡出切换 |
| Lo-Fi 效果 | `r`/`R` 键实时切换 7 档虚拟采样率（含关闭，IIR 低通 + 采样保持） |
| 歌词 | 本地 `.lrc`/`.srt` 与内嵌 USLT 优先，在线来源兜底并缓存；支持时间偏移与全屏歌词浏览 |
| 播放队列 | 临时队列支持“下一首播放”与“加入队尾”，队列面板显示每行时长与队列总时长，收藏集合加载后队列/最近/最常播放浮层行首显示收藏心形标记，`L` 切换收藏、`c` 跳到正在播放项，`a` 把选中项加入歌单、`i` 查看曲目信息，可移除、移动、`S` 随机重排、`o` 按字段排序、`D` 去重、`V` 反转、`X` 移除缺失、清空（入队、清空、移除、移动、重排、排序、反转、去重或移除缺失后 5 秒内可 `u` 撤销最近一次操作）与另存为歌单（`s`）；退出时保存，重启后恢复（跳过已删除曲目） |
| 最近播放 | `5` 打开最近播放浮层，按最新在前显示历史曲目与相对播放时间（刚刚 / 分钟前 / 小时前 / 昨天 / 天前），支持重播、入队、收藏、`a` 加入歌单、`i` 查看曲目信息、`c` 跳到正在播放、逐条移除、`o` 按字段排序、清空与排序撤销（5 秒内 `u` 可撤销最近一次操作，关闭浮层恢复默认排序），历史持久化并去重置顶 |
| 播放统计 | 每首曲目累计播放次数与最近播放时间持久化；曲目信息浮层（`i`）展示统计、添加时间、最近播放的相对/绝对时间、文件大小与解码得到的音频属性（采样率 / 声道 / 位深，如 `44.1 kHz · Stereo · 16-bit`），`6` 打开最常播放浮层（按次数排序、`o` 按字段排序、`a` 加入歌单、`i` 查看曲目信息、`c` 跳到正在播放、支持搜索与清空统计，5 秒内 `u` 可撤销清空或排序），清空最近播放历史不影响累计次数 |
| 渐变色与跑马灯 | 播放中行和播放器标题使用 Catppuccin 渐变；过长文本在列表与播放器中自动滚动 |
| 封面艺术 | 读取内嵌封面渲染为终端色块图（无内嵌封面时回退到同目录 `cover.*` / `folder.*` / `front.*` 图片），懒加载并缓存到磁盘 |
| 全屏播放器 | `f` 键切换（封面 + 播放信息 + 进度条 + 歌词面板 + 控制条） |
| 搜索过滤 | `/` 键实时搜索（搜索框内 `Ctrl+G` / `Ctrl+O` 跳到结果首行 / 末行，歌单添加曲目面板同理），支持 `s:` 艺术家 `a:` 专辑 `t:` 标题 `f:` 格式 `g:` 流派 `y:` 年份 前缀；空格分隔多个词项按 AND 匹配，双引号保留短语（如 `a:"kind of blue"`）；本地曲库、歌单、队列浮层、最近播放浮层与最常播放浮层使用同一套搜索语义 |
| 歌单与收藏 | 歌单列表右侧显示曲目数与总时长（`N tracks · mm:ss`）；曲目列表行首在心形列标记已收藏曲目（收藏集合加载后显示，`L` 切换即时更新）；新建（提交后光标定位到新歌单；重名自动追加 ` (2)` 后缀，保留名 `favorites` 与空白名称被拒绝）/重命名/删除/复制歌单、`w` 导出 / `W` 批量导出过滤结果 / `b` 导入 M3U（如 `--export-playlist` / `--import-playlist` / `--list-playlists` / `--search` / `--stats` 等一次性命令行选项见[命令行](#命令行--command-line)）、`P` 从头播放整单、`I`/`H` 整单追加到队尾 / 下一首播放、`J`/`K` 调整歌单顺序、`V` 反转歌单列表、`o` 按字段排序歌单列表、`S` 随机重排、`o` 按字段排序、`D` 去重（写回歌单）、移除与删除撤销（`u`，5 秒内）、内置收藏歌单 |
| 设置面板 | `,` 键配置音乐目录、p2chip 参数、语言、格式偏好、图标集、右面板模式与折叠状态、曲库排序与在线歌词开关，`Ctrl+R` 触发增量扫描 |
| 多播放模式 | 顺序 / 循环 / 单曲 / 随机 |
| 睡眠定时 | `t` 在 15 / 30 / 60 分钟与关闭之间循环，`T` 取消；状态栏显示剩余分钟倒计时，到期自动暂停并保留播放位置 |
| 状态反馈 | 音量、播放模式、Lo-Fi、歌词偏移与快进快退在状态栏显示本地化瞬态提示（2 秒自动清除） |

---

## 依赖 / Dependencies

### 系统依赖

```bash
# macOS — 必须
xcode-select --install   # 提供 clang（CGO 需要）
brew install ffmpeg      # 8-bit 模式的音频处理

# 8-bit 模式（可选，不使用时无需安装）
pip install p2chip onnxruntime 'scipy<1.12'
brew install fluidsynth
```

> **Linux**：需要 ALSA 开发库 (`libasound2-dev` / `alsa-lib-devel`) 以及 GCC。

### Go 依赖（自动管理）

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — TUI 框架
- [Beep v2](https://github.com/gopxl/beep) — 音频播放
- [dhowden/tag](https://github.com/dhowden/tag) — 音频标签读取
- [id3v2](https://github.com/bogem/id3v2) — 读取内嵌 USLT 歌词
- [go-sqlite3](https://github.com/mattn/go-sqlite3) — SQLite（**需要 CGO**）

---

## 安装 / Installation

```bash
git clone https://github.com/lonsty/music-tui
cd music-tui

# 本地编译（CGO 必须启用）
CGO_ENABLED=1 go build -o music-tui ./cmd/music-tui

./music-tui ~/Music   # 首次运行指定目录
./music-tui           # 后续直接运行，目录从数据库读取
./music-tui --version # 查看版本
./music-tui --help    # 查看用法
```

`--version` / `-v` 输出版本号（本地默认构建显示 `dev`，`build.sh` 与正式发布注入 tag 版本号）后退出；`--help` / `-h` 输出用法后退出。

### 交叉编译 / Cross-compilation

使用 `build.sh`（需要 [zig](https://ziglang.org/)）：

```bash
brew install zig        # macOS 上安装 zig
chmod +x build.sh
./build.sh              # macOS 上：构建 macOS arm64/amd64 + Windows
                        # Linux 上：构建 Linux arm64/amd64 + Windows
```

> **Linux 目标**必须在 Linux 主机上构建（oto/v3 用 `pkg-config alsa` 查找 ALSA 头文件，macOS 上不存在）。  
> Linux 上需要先安装：`sudo apt install libasound2-dev`

也可以通过打 tag 触发 GitHub Actions 自动构建所有平台：

```bash
git tag v1.0.0 && git push origin v1.0.0
```

输出文件 (`bin/`)：

| 文件 | 平台 | 构建主机 |
|------|------|---------|
| `music-tui-darwin-arm64` | macOS Apple Silicon | macOS |
| `music-tui-darwin-amd64` | macOS Intel | macOS |
| `music-tui-linux-amd64` | Linux x86_64 | Linux |
| `music-tui-linux-arm64` | Linux ARM64 | Linux |
| `music-tui-windows-amd64.exe` | Windows x86_64 | macOS 或 Linux |

> **Linux 运行依赖**：`libasound2`（ALSA，桌面 Linux 均预装）和 glibc。  
> **Windows / macOS**：无额外运行时依赖。

---

## 快速上手 / Quick Start

首次启动会自动扫描音乐目录：

1. 默认扫描 `~/Music`；如需更换，按 `,` 打开设置面板
2. 在 **Directory** 栏填入音乐目录，按 `Enter` 保存
3. 任意主视图按 `Ctrl+R` 可随时增量重新扫描
4. 扫描在后台进行，完成后列表自动刷新；期间仍可操作

---

## 快捷键 / Keyboard Shortcuts

<!-- BEGIN GENERATED KEYS -->

### 全局 / Global

| 键 | 功能 |
|----|------|
| `Esc` | 取消 / 关闭 |
| `Ctrl+C` | 立即退出 |
| `q` | 退出 |
| `Space` | 暂停 / 继续 |
| `n` | 下一首 |
| `p` | 上一首 |
| `<` | 快退 5 秒 |
| `>` | 快进 5 秒 |
| `+ / =` | 音量增大 |
| `-` | 音量减小 |
| `m` | 切换播放模式 |
| `M` | 静音 / 取消静音 |
| `b` | 切换 8-bit 音效（转换 + 淡入淡出） |
| `r` | Lo-Fi 降档（降低采样率） |
| `R` | Lo-Fi 升档（提升采样率） |
| `F7` | 播放 / 暂停（媒体键映射） |
| `t` | 切换睡眠定时 |
| `F8` | 停止（媒体键映射） |
| `T` | 取消睡眠定时 |
| `F9` | 下一首（媒体键映射） |
| `F6` | 上一首（媒体键映射） |
| `F11` | 音量减小（媒体键映射） |
| `F12` | 音量增大（媒体键映射） |
| `4` | 打开播放队列 |
| `6` | 最常播放 |
| `f` | 切换全屏 |
| `5` | 打开最近播放 |
| `l` | 切换歌词 / 播放器面板 |
| `\` | 折叠 / 展开右侧面板 |
| `Tab` | 切换标签页 |
| `?` | 显示此帮助 |
| `Ctrl+R` | 重新加载曲库 |

### 普通模式 / Normal

| 键 | 功能 |
|----|------|
| `Esc` | 清除搜索筛选 |
| `Enter` | 播放选中曲目 |
| `/` | 搜索（s: 艺术家  a: 专辑  t: 标题  f: 格式  g: 流派  y: 年份） |
| `a` | 加入歌单 |
| `i` | 曲目信息 |
| `1` | 显示曲目视图 |
| `2` | 显示专辑视图 |
| `3` | 显示艺术家视图 |
| `o` | 切换曲库排序方式 |
| `,` | 设置（音乐目录 · p2chip 选项） |
| `j / ↓` | 向下移动 |
| `k / ↑` | 向上移动 |
| `g` | 跳到顶部 |
| `G` | 跳到底部 |
| `PgDn / Ctrl+D` | 向下翻页 |
| `PgUp / Ctrl+U` | 向上翻页 |
| `c` | 跳到正在播放 |
| `[` | 歌词提前 0.5 秒 |
| `]` | 歌词延后 0.5 秒 |
| `L` | 收藏 / 取消收藏 |
| `e` | 加入队列末尾 |
| `E` | 插到下一首播放 |

### 分组视图 / Groups

| 键 | 功能 |
|----|------|
| `Esc` | 返回 |
| `Enter` | 打开分组 |
| `P` | 播放整组 |
| `j / ↓` | 向下移动 |
| `k / ↑` | 向上移动 |
| `g` | 跳到顶部 |
| `G` | 跳到底部 |
| `PgDn / Ctrl+D` | 向下翻页 |
| `PgUp / Ctrl+U` | 向上翻页 |
| `c` | 跳到正在播放 |
| `/` | 搜索（s: 艺术家  a: 专辑  t: 标题  f: 格式  g: 流派  y: 年份） |
| `a` | 整组加入歌单 |
| `i` | 曲目信息 |
| `L` | 收藏 / 取消收藏 |
| `I` | 整组追加到队列 |
| `H` | 下一首播放整组 |
| `1` | 显示曲目视图 |
| `2` | 显示专辑视图 |
| `3` | 显示艺术家视图 |
| `o` | 切换曲库排序方式 |
| `,` | 设置（音乐目录 · p2chip 选项） |

### 歌单列表 / Playlists

| 键 | 功能 |
|----|------|
| `Esc` | 清除搜索筛选 |
| `Enter` | 打开歌单 |
| `P` | 从头播放歌单 |
| `j / ↓` | 向下移动 |
| `k / ↑` | 向上移动 |
| `g` | 跳到顶部 |
| `G` | 跳到底部 |
| `PgDn / Ctrl+D` | 向下翻页 |
| `PgUp / Ctrl+U` | 向上翻页 |
| `/` | 搜索（s: 艺术家  a: 专辑  t: 标题  f: 格式  g: 流派  y: 年份） |
| `N` | 新建歌单 |
| `F2` | 重命名歌单 |
| `d` | 删除歌单 |
| `I` | 歌单追加到队列 |
| `H` | 下一首播放整个歌单 |
| `u` | 撤销删除或移动（5 秒内） |
| `J` | 歌单下移一位 |
| `K` | 歌单上移一位 |
| `V` | 反转歌单顺序 |
| `y` | 复制歌单 |
| `o` | 排序歌单列表 |
| `w` | 导出歌单为 M3U |
| `W` | 导出过滤后的歌单为 M3U |
| `b` | 从 M3U 导入歌单 |
| `,` | 设置（音乐目录 · p2chip 选项） |

### 歌单曲目 / Playlist tracks

| 键 | 功能 |
|----|------|
| `Esc` | 返回歌单列表 |
| `Enter` | 播放选中曲目 |
| `/` | 搜索（s: 艺术家  a: 专辑  t: 标题  f: 格式  g: 流派  y: 年份） |
| `i` | 曲目信息 |
| `a` | 添加或移除曲目 |
| `x` | 移除曲目 |
| `u` | 撤销移除或重排（5 秒内） |
| `J` | 曲目下移一位 |
| `K` | 曲目上移一位 |
| `S` | 随机重排歌单 |
| `o` | 排序歌单曲目 |
| `D` | 移除重复歌单曲目 |
| `V` | 反转歌单 |
| `,` | 设置（音乐目录 · p2chip 选项） |
| `j / ↓` | 向下移动 |
| `k / ↑` | 向上移动 |
| `g` | 跳到顶部 |
| `G` | 跳到底部 |
| `PgDn / Ctrl+D` | 向下翻页 |
| `PgUp / Ctrl+U` | 向上翻页 |
| `c` | 跳到正在播放 |
| `[` | 歌词提前 0.5 秒 |
| `]` | 歌词延后 0.5 秒 |
| `L` | 收藏 / 取消收藏 |
| `e` | 加入队列末尾 |
| `E` | 插到下一首播放 |

### 全屏 / Fullscreen

| 键 | 功能 |
|----|------|
| `Esc / f` | 切换全屏 |
| `Enter` | 定位到选中歌词行 |
| `↑ / k` | 向上浏览歌词 |
| `↓ / j` | 向下浏览歌词 |
| `[ / ,` | 歌词提前 0.5 秒 |
| `] / .` | 歌词延后 0.5 秒 |

### 队列浮层 / Queue

| 键 | 功能 |
|----|------|
| `Esc` | 清除搜索筛选 |
| `Enter` | 播放队列选中的曲目 |
| `j / ↓` | 向下移动 |
| `k / ↑` | 向上移动 |
| `g` | 跳到顶部 |
| `G` | 跳到底部 |
| `PgDn / Ctrl+D` | 向下翻页 |
| `PgUp / Ctrl+U` | 向上翻页 |
| `c` | 跳到正在播放 |
| `/` | 搜索（s: 艺术家  a: 专辑  t: 标题  f: 格式  g: 流派  y: 年份） |
| `a` | 加入歌单 |
| `i` | 曲目信息 |
| `L` | 收藏 / 取消收藏 |
| `x` | 移除曲目 |
| `C` | 清空播放队列 |
| `u` | 撤销入队、清空、移除、移动、重排、排序或去重（5 秒内） |
| `D` | 移除重复队列条目 |
| `J` | 曲目下移一位 |
| `X` | 移除缺失队列条目 |
| `V` | 反转队列 |
| `s` | 队列保存为歌单 |
| `S` | 随机重排队列 |
| `o` | 排序队列 |
| `K` | 曲目上移一位 |
| `w` | 导出队列为 M3U |

### 最近播放 / Recent

| 键 | 功能 |
|----|------|
| `Esc` | 清除搜索筛选 |
| `Enter` | 播放选中曲目 |
| `j / ↓` | 向下移动 |
| `k / ↑` | 向上移动 |
| `g` | 跳到顶部 |
| `G` | 跳到底部 |
| `PgDn / Ctrl+D` | 向下翻页 |
| `PgUp / Ctrl+U` | 向上翻页 |
| `c` | 跳到正在播放 |
| `/` | 搜索（s: 艺术家  a: 专辑  t: 标题  f: 格式  g: 流派  y: 年份） |
| `a` | 加入歌单 |
| `i` | 曲目信息 |
| `L` | 收藏 / 取消收藏 |
| `e` | 加入队列末尾 |
| `E` | 插到下一首播放 |
| `C` | 清空历史 |
| `x` | 从历史中移除 |
| `u` | 撤销清空 / 移除（5 秒内） |
| `o` | 排序最近播放 |
| `w` | 导出最近播放为 M3U |

### 最常播放 / Top played

| 键 | 功能 |
|----|------|
| `Esc` | 清除搜索筛选 |
| `Enter` | 播放选中的最常播放曲目 |
| `j / ↓` | 向下移动 |
| `k / ↑` | 向上移动 |
| `g` | 跳到顶部 |
| `G` | 跳到底部 |
| `PgDn / Ctrl+D` | 向下翻页 |
| `PgUp / Ctrl+U` | 向上翻页 |
| `c` | 跳到正在播放 |
| `/` | 搜索（s: 艺术家  a: 专辑  t: 标题  f: 格式  g: 流派  y: 年份） |
| `a` | 加入歌单 |
| `i` | 曲目信息 |
| `L` | 收藏 / 取消收藏 |
| `e` | 加入队列末尾 |
| `E` | 插到下一首播放 |
| `C` | 清空播放统计 |
| `x` | 移除曲目播放统计 |
| `u` | 撤销清空 / 移除统计（5 秒内） |
| `o` | 排序最常播放 |
| `w` | 导出最常播放为 M3U |

### 设置浏览 / Settings browse

| 键 | 功能 |
|----|------|
| `Esc` | 关闭 |
| `Enter` | 编辑字段 / 切换取值 |
| `↑ / k` | 向上滚动 |
| `↓ / j` | 向下滚动 |
| `Ctrl+R` | 重新加载曲库 |

### 设置编辑 / Settings edit

| 键 | 功能 |
|----|------|
| `Esc` | 取消 / 关闭 |
| `Enter` | 保存 |
| `Ctrl+R` | 重新加载曲库 |

<!-- END GENERATED KEYS -->

在“加入歌单”浮层中按 `N` 可直接新建歌单并加入当前曲目。

### 多媒体键映射 / Media Key Mapping

终端程序无法直接接收系统媒体键（⏯ ⏭ ⏮）。music-tui 的做法是：将以下 F 键定义为"媒体键接收端"，由用户通过系统工具把媒体键重映射为对应的 F 键，按下媒体键时系统实际发出的是 F 键事件，终端转发给 music-tui。

| F 键 | 功能 |
|------|------|
| `F6` | 上一曲 |
| `F7` | 播放 / 暂停 |
| `F8` | 停止 |
| `F9` | 下一曲 |
| `F11` | 音量减 |
| `F12` | 音量加 |

#### macOS — Karabiner-Elements（推荐）

[Karabiner-Elements](https://karabiner-elements.pqrs.org/) 是 macOS 上最可靠的按键重映射工具，无需命令行配置。

**方式一：图形界面（Simple Modifications）**

1. 打开 Karabiner-Elements → **Simple Modifications** 标签
2. 选择目标键盘，点击 **Add item**，添加以下映射：

| From（按下的键） | To（发送的键） |
|----------------|--------------|
| `rewind` | `f6` |
| `play_or_pause` | `f7` |
| `fastforward` | `f9` |
| `volume_decrement` | `f11` |
| `volume_increment` | `f12` |

**方式二：JSON 配置文件**

将以下内容保存为 `~/.config/karabiner/assets/complex_modifications/music-tui.json`，然后在 Karabiner-Elements → **Complex Modifications** → **Add rule** 中启用：

```json
{
  "title": "music-tui media keys",
  "rules": [
    {
      "description": "Map media keys to F6-F12 for music-tui",
      "manipulators": [
        {
          "type": "basic",
          "from": { "consumer_key_code": "rewind" },
          "to": [{ "key_code": "f6" }]
        },
        {
          "type": "basic",
          "from": { "consumer_key_code": "play_or_pause" },
          "to": [{ "key_code": "f7" }]
        },
        {
          "type": "basic",
          "from": { "consumer_key_code": "fastforward" },
          "to": [{ "key_code": "f9" }]
        },
        {
          "type": "basic",
          "from": { "consumer_key_code": "volume_decrement" },
          "to": [{ "key_code": "f11" }]
        },
        {
          "type": "basic",
          "from": { "consumer_key_code": "volume_increment" },
          "to": [{ "key_code": "f12" }]
        }
      ]
    }
  ]
}
```

> **注意**：此配置会将媒体键全局重映射为 F 键，macOS 系统自带的媒体控制（控制 Music.app 等）将不再响应。如需仅在终端聚焦时生效，可在 Complex Modifications 中为每条规则添加 `"conditions": [{"type": "frontmost_application_if", "bundle_identifiers": ["com.apple.Terminal", "com.googlecode.iterm2"]}]`。

#### macOS — skhd

[skhd](https://github.com/koekeishiya/skhd) 原生支持媒体键绑定，无需 Karabiner，更轻量。

```sh
brew install koekeishiya/formulae/skhd
skhd --install-service && skhd --start-service
```

**授权辅助功能**（必须，否则 skhd 无法监听按键）：

系统设置 → 隐私与安全 → 辅助功能 → 点击 `+` 添加 `/opt/homebrew/bin/skhd` → 开启开关

在 `~/.skhdrc`（或 `~/.config/skhd/skhdrc`）中添加：

```
play       : osascript -e 'tell application "System Events" to key code 96'   # F7 播放/暂停
previous   : osascript -e 'tell application "System Events" to key code 97'   # F6 上一曲
next       : osascript -e 'tell application "System Events" to key code 101'  # F9 下一曲
rewind     : osascript -e 'tell application "System Events" to key code 100'  # F8 停止
sound_down : osascript -e 'tell application "System Events" to key code 103'  # F11 音量减
sound_up   : osascript -e 'tell application "System Events" to key code 111'  # F12 音量加
```

重载配置：

```sh
skhd -r
```

> **注意**：skhd 拦截媒体键是全局生效的，系统其他应用（如 Music.app）将不再收到这些键。

#### Linux — xbindkeys + xdotool

```sh
# 安装工具
sudo apt install xbindkeys xdotool   # Debian/Ubuntu
sudo dnf install xbindkeys xdotool   # Fedora

# 生成默认配置
xbindkeys --defaults > ~/.xbindkeysrc
```

在 `~/.xbindkeysrc` 中追加：

```sh
# music-tui 媒体键映射
"xdotool key F7"
  XF86AudioPlay

"xdotool key F6"
  XF86AudioPrev

"xdotool key F9"
  XF86AudioNext

"xdotool key F8"
  XF86AudioStop

"xdotool key F11"
  XF86AudioLowerVolume

"xdotool key F12"
  XF86AudioRaiseVolume
```

```sh
# 重新加载配置（无需重启）
pkill xbindkeys; xbindkeys
```

> 提示：在主视图内用 `Space`/`n`/`p`/`+`/`-` 快捷键效果相同。浮层为模态，浮层内仍可用媒体 F 键、`Esc`、`?` 与 `Ctrl+R`。

## 命令行 / Command Line

`music-tui [music-dir]` 启动 TUI（首次启动指定音乐目录）并支持以下一次性命令行选项。

除直接启动 TUI 外，`music-tui` 还提供一次性命令行模式：打开本地数据库、完成一次读写后立即退出，不启动 TUI、不初始化音频。全部选项与完整说明以 `music-tui --help` 为准，下表按帮助输出的六个主题分组给出摘要。

- 一次性模式之间互斥：同时传入两个模式（如 `--history --top-played`、`--clear-queue --stats`）以退出码 2 退出并输出可读错误。
- 修饰旗标不属于模式：`--export-out <路径>` 配合 `--export-playlist` / `--search` / `--history` / `--top-played` 写出 M3U；`--absolute` 配合 M3U 导出模式写出绝对路径；`--query <查询>` 配合 `--export-playlist` / `--export-queue` / `--export-all-playlists` 筛选导出曲目，配合 `--history` / `--top-played` / `--scrobble-export`（含 JSON）过滤收听记录，配合 `--create-playlist` 按查询预置曲目，或配合 `--list-tracks[-json]` / `--queue-tracks[-json]` 过滤列表；`--sort-by-field <字段>` 配合 `--history` / `--history-json` / `--top-played` / `--top-played-json` 排序；`--sort-by <字段>` 配合 `--list-playlists[-json]`（字段为 `name` / `tracks` / `duration` / `added`）、`--list-lyrics-offsets[-json]`（字段为 `path` / `offset` / `id`）及 `--list-tracks[-json]` / `--search[-json]`（含 `--export-out` 导出）/ `--playlist-tracks[-json]` / `--queue-tracks[-json]` / `--export-playlist` / `--export-queue` / `--export-all-playlists` / `--sort-playlist` / `--sort-queue` 排序；`--limit <N>` 亦适用于 `--list-playlists[-json]`、 `--export-playlist` / `--export-queue` / `--export-all-playlists` 截断导出条数；`--query` 亦配合 `--export-all-playlists` 过滤每个歌单、`--export-queue` 过滤队列导出、`--queue-playlist[-next]` 过滤整单入队；`--dry-run` 配合清理、删除、排序、随机重排、复制、合并、改名、去重、队列入队 / 移动 / 反转 / 排序、歌单按路径或查询增删等写模式只打印 `Would ...` 预览而不改动数据。
- JSON 输出：`--*-json` 模式输出机器可读结果；数组无结果为 `[]`，对象无内容为 `{}`，时间为 UTC RFC3339 或 `null`，未知格式为 `Unknown`。字段契约见 `openspec/specs/cli-launcher/spec.md`。

**通用 / General**

| 选项 | 说明 |
|------|------|
| `-h`, `--help` | 按主题分组打印全部选项并退出 |
| `-v`, `--version` | 打印版本号并退出 |
| `--dry-run` | 预览任意受支持的写模式（清理 / 删除 / 排序 / 随机重排 / 复制 / 合并 / 改名 / 去重 / 队列变更 / 歌单曲目增删），只打印 `Would ...` 摘要，不改动数据；也适用于 M3U 导出模式（`--export-playlist` / `--export-queue` / `--export-all-playlists` / `--search`/`--list-tracks`/`--history`/`--top-played` 配合 `--export-out`），打印 `Would export N tracks to <路径>` 且不写文件 |
| `--paths` / `--paths-json` | 输出解析后的数据目录、数据库文件、封面 / 歌词缓存目录与音乐目录（文本 / JSON） |
| `--completion <shell>` | 输出 bash / zsh / fish 补全脚本（由当前全部选项生成） |

**曲库 / Library**

| 选项 | 说明 |
|------|------|
| `--sync [目录]` | 增量扫描并同步曲库，打印新增 / 更新 / 删除数量；`--dry-run` 只比较 mtime 并打印 `Would sync: A added, U updated, R removed` |
| `--sync-json [目录]` | 同上，输出 `{added, updated, deleted, error}` JSON |
| `--search <查询>` / `--search-json <查询>` | 按与 TUI 相同的搜索语义匹配曲库，打印 `艺术家<TAB>标题<TAB>路径` 与 `Matched N tracks` / JSON 数组；配合 `--export-out` 导出 M3U（支持 `--dry-run`）；可用 `--sort-by <字段>` 排序、`--limit <N>` 截断 |
| `--search-queue <查询>` | 把匹配曲目追加到持久化队列（跳过已排队 ID），打印 `Queued N tracks`；支持 `--dry-run`；可用 `--sort-by <字段>` 排序、`--limit <N>` 截断后再入队 |
| `--search-json <查询>` | 同上查询，输出 JSON 数组（含 `album` 字段） |
| `--track-info <路径>` | 打印单曲完整元数据（标签、格式、时长、大小、音频属性、统计、时间戳） |
| `--track-info-json <路径>` | 同上，输出单个 JSON 对象 |
| `--list-tracks` / `--list-tracks-json` | 按曲库默认顺序列出全部曲目（`艺术家<TAB>标题<TAB>路径` 加 `<N> tracks` / JSON 数组）；可用 `--query <查询>` 过滤、`--sort-by <字段>` 排序、`--limit <N>` 截断；`--list-tracks --export-out <路径>` 导出 M3U（支持 `--absolute` 与 `--dry-run`） |
| `--stats` | 打印曲库统计（曲目数、总时长、格式分布、歌单数、历史条数） |
| `--stats-json` | 同上，输出 JSON 对象 |
| `--missing-files` / `--missing-files-json` | 报告曲库中路径已不存在于磁盘的曲目（`艺术家<TAB>标题<TAB>路径` 加 `<N> missing files` / JSON 数组；可用 `--query <查询>` 过滤、`--sort-by <字段>` 排序、`--limit <N>` 截断），只读 |
| `--prune-missing` | 删除曲库中文件已不存在的曲目，并清理其歌单引用、播放历史、累计统计与歌词偏移（支持 `--dry-run` 预览） |
| `--duplicate-report` / `--duplicate-report-json` | 报告按 艺术家/专辑/标题 判定的重复曲目组（文本 / JSON；可用 `--query <查询>` 保留任一成员匹配的组、`--limit <N>` 按组数截断），只读 |

**歌单 / Playlists**

| 选项 | 说明 |
|------|------|
| `--export-playlist <名称>` | 导出歌单为 M3U（可用 `--export-out` 指定路径；`--query <查询>` 只导出匹配曲目，`--sort-by <字段>` 排序、`--limit <N>` 截断，`--absolute` 写绝对路径；支持 `--dry-run` 预览） |
| `--export-out <路径>` | `--export-playlist` / `--search` / `--history` / `--top-played` / `--list-tracks` 的输出路径 |
| `--absolute` | 配合 M3U 导出模式（`--export-playlist` / `--search`+`--export-out` / `--history` / `--top-played` / `--export-queue` / `--export-all-playlists`）把导出的曲目路径写成绝对路径，不改动数据库 |
| `--import-playlist <路径>` | 导入 M3U 为新歌单（`--import-name` 指定名称；支持 `--dry-run`） |
| `--import-name <名称>` | `--import-playlist` 的歌单名称 |
| `--list-playlists` / `--list-playlists-json` | 列出歌单及曲目数（文本 / JSON；可用 `--query <查询>` 按名称过滤、`--sort-by name|tracks|duration|added` 排序、`--limit <N>` 截断） |
| `--playlist-tracks <名称>` / `--playlist-tracks-json <名称>` | 列出歌单曲目（文本 / JSON，`favorites` 不区分大小写；可配合 `--query <查询>` 过滤、`--sort-by <字段>` 排序、`--limit <N>` 截断） |
| `--rename-playlist <旧名> --rename-to <新名>` | 重命名歌单（去除首尾空白；目标名已被占用或为保留名 `favorites` 时报错；支持 `--dry-run`） |
| `--delete-playlist <名称>` | 删除歌单（内置收藏不可删除；支持 `--dry-run`） |
| `--playlist-add <名称> --track <路径>…` / `--playlist-remove <名称> --track <路径>…` | 向歌单追加 / 从歌单移除曲目（支持 `--dry-run`） |
| `--playlist-add-search <名称> --query <查询>` / `--playlist-remove-search <名称> --query <查询>` | 按与 `--search` 相同的查询语义把匹配曲目加入 / 移出歌单（跳过已存在 / 未在歌单中的曲目；可用 `--sort-by <字段>` 排序、`--limit <N>` 截断；支持 `--dry-run`） |
| `--query <查询>` | 配合 `--export-playlist` / `--export-queue` / `--export-all-playlists` / `--playlist-tracks` / `--playlist-tracks-json` / `--list-tracks[-json]` / `--queue-tracks[-json]` 筛选输出曲目（队列与队列列表仅保留仍在曲库且匹配的条目），配合 `--playlist-add-search` / `--playlist-remove-search` 按查询增删，配合 `--queue-playlist[-next]` 按查询整单入队，或配合 `--create-playlist` 按查询预置新歌单曲目（与 `--track` 互斥） |
| `--sort-playlist <名称> --sort-by <字段>` | 按字段（`title`、`album`、`year`、`duration`、`format`、`added`、`artist_album`）重排并写回歌单（支持 `--dry-run`） |
| `--move-playlist <名称> --to-position <下标>` | 把歌单移动到 0 起始位置（越界夹紧；内置收藏不可移动；支持 `--dry-run`） |
| `--move-playlist-track <名称> --track <路径> --to-position <下标>` | 把歌单中指定曲目移动到 0 起始位置（越界夹紧；支持 `--dry-run`） |
| `--shuffle-playlist <名称>` | 随机重排歌单（支持 `--dry-run`） |
| `--reverse-playlist <名称>` | 反转歌单曲目顺序（支持 `--dry-run`） |
| `--copy-playlist <名称> [--copy-to <新名>]` | 复制歌单（支持 `--dry-run`） |
| `--merge-playlist <源> --into-playlist <目标>` | 把源歌单曲目追加到目标歌单（跳过重复；支持 `--dry-run`） |
| `--playlist-diff <源> --against-playlist <目标>` | 比较两个歌单：默认列出仅源歌单有的曲目，`--common` 列出交集，`--only-in-target` 列出仅目标歌单有的曲目（可用 `--query <查询>` 过滤、`--sort-by <字段>` 排序、`--limit <N>` 截断） |
| `--playlist-diff-json <源> --against-playlist <目标>` | 同 `--playlist-diff`，输出 JSON 对象（`source` / `target` / `mode` / `count` / `tracks`；支持 `--query` / `--sort-by` / `--limit`） |
| `--export-all-playlists [--export-dir <目录>]` | 批量导出全部歌单到目录（不覆盖已有文件；可配合 `--query <查询>` 过滤、`--sort-by <字段>` 排序、`--limit <N>` 截断每个歌单；支持 `--dry-run` 预览） |
| `--import-all-playlists <目录>` | 批量导入目录内全部 M3U 为新歌单（支持 `--dry-run`） |
| `--dedupe-playlist <名称>` / `--dedupe-all-playlists` | 去除单个 / 全部歌单重复曲目（支持 `--dry-run`） |
| `--create-playlist <名称> [--track <路径>…] [--query <查询>]` | 新建歌单（给出 `--track` 时按参数顺序、或给出 `--query` 时按曲库默认顺序匹配的曲目预置新歌单并输出 `Created playlist <名称> (<N> tracks)`；`--query` 模式可用 `--sort-by <字段>` 排序、`--limit <N>` 截断，`--track` 模式不受影响；`--track` 与 `--query` 互斥；支持 `--dry-run`） |
| `--save-queue-playlist <名称>` | 把持久化队列保存为新歌单（支持 `--dry-run`） |

**播放队列 / Play queue**

| 选项 | 说明 |
|------|------|
| `--queue <路径>` | 向持久化队列追加曲目（可重复；支持 `--dry-run`） |
| `--queue-next <路径>` | 把曲目插入持久化队列头部（可重复，跳过已排队 ID；支持 `--dry-run`） |
| `--import-queue-next <路径>` | 把 M3U 曲目插入持久化队列头部（跳过已排队 ID 与未知路径；支持 `--dry-run`） |
| `--import-queue <路径>` | 把 M3U 曲目追加到持久化队列（支持 `--dry-run`） |
| `--export-queue <路径>` | 把持久化队列导出为 M3U（支持 `--absolute`；`--query <查询>` 只导出仍在曲库且匹配的曲目，`--sort-by <字段>` 只重排库内条目，`--limit <N>` 截断写出条数；支持 `--dry-run` 预览） |
| `--queue-tracks` / `--queue-json` | 查看持久化队列（文本 / JSON，含缺失条目标记；可用 `--query <查询>` 过滤、`--sort-by <字段>` 排序库内条目（缺失条目保持原位，同 `--sort-queue`）、`--limit <N>` 截断） |
| `--queue-remove <路径>` | 从队列移除指定路径（可重复；支持 `--dry-run`） |
| `--queue-prune` | 移除队列中已不在曲库的条目（支持 `--dry-run`） |
| `--queue-move <路径> --to-index <下标>` | 移动队列曲目到 0 起始下标（越界自动收敛；支持 `--dry-run`） |
| `--queue-reverse` | 反转队列顺序（支持 `--dry-run`） |
| `--shuffle-queue` | 随机重排持久化队列（含缺失条目，Fisher-Yates；支持 `--dry-run`） |
| `--dedupe-queue` | 移除持久化队列中的重复条目（保留首次出现顺序，含悬空 ID；支持 `--dry-run`） |
| `--queue-playlist <名称>` | 把歌单曲目按顺序追加到队列末尾，跳过已在队列的曲目（支持 `--dry-run`；可配合 `--query <查询>` 只入队匹配曲目，`--sort-by <字段>` 排序、`--limit <N>` 截断） |
| `--queue-playlist-next <名称>` | 把歌单曲目中尚未入队的曲目按顺序插入队头（下一批播放；支持 `--dry-run`；可配合 `--query <查询>` 只入队匹配曲目，`--sort-by <字段>` 排序、`--limit <N>` 截断） |
| `--sort-queue --sort-by <字段>` | 按字段（`title`、`album`、`year`、`duration`、`format`、`added`、`artist_album`）稳定排序队列中仍在曲库的条目，缺失条目保持原位置（支持 `--dry-run`） |
| `--clear-queue` | 清空持久化队列 |

**历史与统计 / History & stats**

| 选项 | 说明 |
|------|------|
| `--history` / `--history-json` | 最近播放（默认最新在前；文本 / JSON；可配合 `--export-out`；`--query <查询>` 过滤、`--sort-by-field` 排序、`--limit` 截断；`--export-out` 配合 `--dry-run` 预览） |
| `--top-played` / `--top-played-json` | 最常播放（默认播放次数降序；文本 / JSON；可配合 `--export-out`；`--query <查询>` 过滤、`--sort-by-field` 排序、`--limit` 截断；`--export-out` 配合 `--dry-run` 预览） |
| `--sort-by-field <字段>` | 对最近播放 / 最常播放按 `title`、`artist`、`album`、`format`、`year`、`duration` 稳定排序 |
| `--limit <N>` | 仅输出 `--history` / `--top-played` 排序后，或 `--list-tracks[-json]` / `--search[-json]` / `--queue-tracks` / `--queue-json` / `--playlist-tracks[-json]` / `--export-playlist` / `--export-queue` / `--export-all-playlists` 过滤排序后的前 N 条（摘要计数与导出随截断结果） |
| `--remove-history <路径>…` | 从最近播放历史移除指定曲目（可重复；未知或不在历史中静默跳过；支持 `--dry-run`） |
| `--remove-stats <路径>…` | 从累计播放统计移除指定曲目（可重复；未知或无统计静默跳过；不改播放历史；支持 `--dry-run`） |
| `--clear-history` / `--clear-stats` | 清空最近播放历史 / 累计播放统计 |
| `--session` / `--session-json` | 输出已保存的播放会话（上次曲目、位置、音量、播放模式、Lo-fi、队列条数；文本 / JSON），只读 |
| `--scrobble-export` / `--scrobble-export-json` | 按播放时间从旧到新导出播放历史为 `艺术家<TAB>标题<TAB>专辑<TAB>时间` 记录（文本 / JSON），可配合 `--query <查询>` 过滤与 `--limit <N>` 截断，只读 |

**设置与数据 / Settings & data**

| 选项 | 说明 |
|------|------|
| `--lyrics-offset <路径> --offset-ms <毫秒>` | 设置单曲歌词偏移（±30000 毫秒；支持 `--dry-run`） |
| `--lyrics-export <路径>` / `--lyrics-export-json <路径>` | 导出曲目的本地歌词（同目录 `.lrc` / `Lyrics/` / `lyrics/` / `.srt` / 内嵌 USLT；同步歌词带 `[MM:SS.CC]` 前缀，末尾 `<N> lines` / JSON 对象），只读 |
| `--list-lyrics-offsets` / `--list-lyrics-offsets-json` | 列出已保存歌词偏移（文本 / JSON，JSON 保留孤立键；可用 `--query <查询>` 按路径或 ID 过滤、`--sort-by path|offset|id` 排序、`--limit <N>` 截断，文本模式先跳过孤立键再截断） |
| `--clear-lyrics-offsets` / `--clear-lyrics-cache` | 清除全部歌词偏移 / 在线歌词缓存 |
| `--cover-cache-info` | 打印封面缓存文件数与总大小 |
| `--clear-cover-cache` | 清空封面缓存文件（支持 `--dry-run` 预览） |
| `--get-setting <键>` / `--set-setting <键>=<值>` | 读取单个设置项 / 写入设置项（可重复；`--set-setting` 支持 `--dry-run`） |
| `--list-settings` / `--list-settings-json` | 列出全部设置（`key<TAB>value` / JSON 对象；可用 `--query <查询>` 按键或值过滤、`--sort-by key|value` 排序、`--limit <N>` 截断） |
| `--unset-setting <键>…` | 删除设置项（可重复） |
| `--export-backup <路径>` / `--import-backup <路径>` | 导出一致性数据库快照 / 校验后整体恢复数据库（均支持 `--dry-run` 预览） |
| `--check-db` / `--check-db-json` | 运行 SQLite 完整性检查并输出摘要（文本 / JSON），损坏时退出 1 |

---

## 数据存储 / Data Storage

| 路径 | 内容 |
|------|------|
| `~/.local/share/music-tui/music-tui.db` | SQLite 数据库：曲库、配置、会话状态（含恢复用的播放队列 `queue_ids`） |
| `~/.cache/music-tui/covers/` | 封面图缓存（按文件路径 SHA256 命名） |
| `~/.cache/music-tui/lyrics/` | 在线歌词缓存（30 天有效） |
| `$TMPDIR/music-tui-*/` | 8-bit 转换临时文件（退出时自动清理） |

XDG 环境变量 `XDG_DATA_HOME` / `XDG_CACHE_HOME` 受支持。

---

## 歌词 / Lyrics

播放当前曲目时会自动加载歌词，来源顺序：

1. 音频同目录的 `<文件名>.lrc`、`Lyrics/<文件名>.lrc`、`lyrics/<文件名>.lrc` 或 `<文件名>.srt`
2. 内嵌 USLT 歌词标签
3. 在线歌词（lrclib.net），结果缓存到 `~/.cache/music-tui/lyrics/`，有效期 30 天；无歌词的空结果同样缓存；可在设置面板「在线歌词 / Online lyrics」字段关闭（设置键 `lyrics_online=0`，关闭后只查本地 `.lrc`，不读取缓存也不发起在线请求）

同步歌词按时间轴逐行高亮；纯文本歌词静态显示，不参与偏移。

- 列表视图：`[` 歌词提前 0.5 秒，`]` 歌词延后 0.5 秒（范围 ±30 秒，按曲目持久化）；存在同步歌词且偏移不为 0 时，状态栏与全屏歌词标题常驻显示偏移徽标（如 `+1.5s`）
- 全屏歌词视图（`f`）：`↑/k`、`↓/j` 手动浏览，`Enter` 跳转到选中歌词行，`,` 与 `.` 为偏移等效键；手动浏览后约 5 秒自动恢复跟随播放
- `l` 切换右侧面板的播放器 / 歌词模式，`\` 折叠右侧面板

网络失败或超时按无歌词处理，不影响播放；切歌会取消上一笔未完成的在线请求。

想查看已保存的按曲目歌词偏移可运行 `music-tui --list-lyrics-offsets`（每行 `路径<TAB>毫秒<TAB>+1.5s`）或 `--list-lyrics-offsets-json`（孤立键保留 `path: null`）。

想强制重新拉取在线歌词可运行 `music-tui --clear-lyrics-cache` 清空本地歌词缓存（默认 `~/.cache/music-tui/lyrics/`，遵循 `XDG_CACHE_HOME`），打印 `Cleared N lyrics cache entries`。

---

## 8-bit 芯片模式 / 8-bit Mode

按 `b` 键时：

1. 状态栏显示 **8-bit Converting…**
2. 后台调用 `p2chip` 将当前曲目转换为芯片音乐风格 MP3（约 10–60 秒）
3. 转换完成后 1.2 秒淡出原曲、淡入 8-bit 版本，自动跳转到相同时间点
4. 状态栏显示 **8-bit**

再次按 `b` 淡出切回原曲。已转换文件缓存在临时目录，同一曲目再次按 `b` 无需重新转换。

切歌时若处于 8-bit 模式，新曲目自动触发转换。

**p2chip 参数**（设置面板 Options 栏）示例：

```
--sf2 nes --onset 0.6 --trim 0:60
--sf2 gameboy --min-note 200
```

---

## Lo-Fi 模式 / Lo-Fi Mode

`r` 键降低虚拟采样率（效果更重），`R` 键升高（效果减弱）。共 7 档（含关闭）：

| 档位 | 虚拟采样率 | 状态栏 |
|------|-----------|--------|
| 0 | off | — |
| 1 | 11.0 kHz | `11.0k` |
| 2 | 5.5 kHz | `5.5k` |
| 3 | 2.8 kHz | `2.8k` |
| 4 | 1.4 kHz | `1.4k` |
| 5 | 689 Hz | `689` |
| 6 | 344 Hz | `344` |

IIR 低通滤波器防止混叠，保持干净的降采样质感（无噪声）。

---

## 开发 / Development

构建门禁、依赖环境与提交流程见 [CONTRIBUTING.md](./CONTRIBUTING.md)；架构边界见 [ARCHITECTURE.md](./ARCHITECTURE.md)；行为规格见 `openspec/specs/`。

真实音频播放测试默认跳过；设置环境变量 `MUSIC_TUI_TEST_MP3=/path/to/track.mp3` 后运行 `go test ./internal/audio/...` 可启用。

---

## 许可证 / License

MIT，详见 [LICENSE](./LICENSE)。`--sort-by-field` 排序、`--limit` 截断；`--export-out` 配合 `--dry-run` 预览）le Tea，支持本地 MP3 / FLAC / WAV / OGG、SQLite 曲库持久化、歌词与芯片音乐风格转换。

A terminal music player built with Go and Bubble Tea. Plays local MP3, FLAC, WAV and OGG files, persists the library in SQLite, shows synced lyrics, and can convert tracks to chiptune style via [p2chip](https://github.com/lonsty/p2chip).

---

## 功能特性 / Features

| 功能 | 说明 |
|------|------|
| 多格式本地播放 | 支持 MP3 / FLAC / WAV / OGG；暂停、继续、上一曲/下一曲，切歌时自动播放；自动前进（`n` 或曲终）遇到无法打开的曲目时自动跳到下一首可播放曲目，队列中的坏条目被跳过丢弃 |
| 曲库持久化 | SQLite 存储曲目及完整标签（专辑艺术家、年份、曲目编号、流派等），启动无需重新扫描 |
| 排序 | 默认按专辑艺术家 → 年份 → 专辑 → 曲目编号排列；`o` 键循环切换标题 / 专辑 / 年份 / 时长 / 格式音质 / 最近添加排序并持久化 |
| 浏览视图 | 曲目 / 专辑 / 艺术家三种层级，支持下钻与返回；曲目列表与歌单曲目头部在计数后显示当前显示曲目的总时长；专辑 / 艺术家层级 `I`/`H` 整组入队、`P` 整组播放、`a` 整组加入歌单 |
| 格式偏好 | 全部 / 无损优先 / 仅无损 / 仅 MP3，偏好持久化 |
| 会话恢复 | 退出后再次打开自动恢复播放位置、音量、播放模式、Tab 与光标位置等 |
| 芯片音乐模式 | `b` 键调用 p2chip 将当前曲目转换为 8-bit 风格，1.2 秒淡入淡出切换 |
| Lo-Fi 效果 | `r`/`R` 键实时切换 7 档虚拟采样率（含关闭，IIR 低通 + 采样保持） |
| 歌词 | 本地 `.lrc`/`.srt` 与内嵌 USLT 优先，在线来源兜底并缓存；支持时间偏移与全屏歌词浏览 |
| 播放队列 | 临时队列支持“下一首播放”与“加入队尾”，队列面板显示每行时长与队列总时长，收藏集合加载后队列/最近/最常播放浮层行首显示收藏心形标记，`L` 切换收藏、`c` 跳到正在播放项，`a` 把选中项加入歌单、`i` 查看曲目信息，可移除、移动、`S` 随机重排、`o` 按字段排序、`D` 去重、`V` 反转、`X` 移除缺失、清空（入队、清空、移除、移动、重排、排序、反转、去重或移除缺失后 5 秒内可 `u` 撤销最近一次操作）与另存为歌单（`s`）；退出时保存，重启后恢复（跳过已删除曲目） |
| 最近播放 | `5` 打开最近播放浮层，按最新在前显示历史曲目与相对播放时间（刚刚 / 分钟前 / 小时前 / 昨天 / 天前），支持重播、入队、收藏、`a` 加入歌单、`i` 查看曲目信息、`c` 跳到正在播放、逐条移除、`o` 按字段排序、清空与排序撤销（5 秒内 `u` 可撤销最近一次操作，关闭浮层恢复默认排序），历史持久化并去重置顶 |
| 播放统计 | 每首曲目累计播放次数与最近播放时间持久化；曲目信息浮层（`i`）展示统计、添加时间、最近播放的相对/绝对时间、文件大小与解码得到的音频属性（采样率 / 声道 / 位深，如 `44.1 kHz · Stereo · 16-bit`），`6` 打开最常播放浮层（按次数排序、`o` 按字段排序、`a` 加入歌单、`i` 查看曲目信息、`c` 跳到正在播放、支持搜索与清空统计，5 秒内 `u` 可撤销清空或排序），清空最近播放历史不影响累计次数 |
| 渐变色与跑马灯 | 播放中行和播放器标题使用 Catppuccin 渐变；过长文本在列表与播放器中自动滚动 |
| 封面艺术 | 读取内嵌封面渲染为终端色块图（无内嵌封面时回退到同目录 `cover.*` / `folder.*` / `front.*` 图片），懒加载并缓存到磁盘 |
| 全屏播放器 | `f` 键切换（封面 + 播放信息 + 进度条 + 歌词面板 + 控制条） |
| 搜索过滤 | `/` 键实时搜索（搜索框内 `Ctrl+G` / `Ctrl+O` 跳到结果首行 / 末行，歌单添加曲目面板同理），支持 `s:` 艺术家 `a:` 专辑 `t:` 标题 `f:` 格式 `g:` 流派 `y:` 年份 前缀；空格分隔多个词项按 AND 匹配，双引号保留短语（如 `a:"kind of blue"`）；本地曲库、歌单、队列浮层、最近播放浮层与最常播放浮层使用同一套搜索语义 |
| 歌单与收藏 | 歌单列表右侧显示曲目数与总时长（`N tracks · mm:ss`）；曲目列表行首在心形列标记已收藏曲目（收藏集合加载后显示，`L` 切换即时更新）；新建（提交后光标定位到新歌单；重名自动追加 ` (2)` 后缀，保留名 `favorites` 与空白名称被拒绝）/重命名/删除/复制歌单、`w` 导出 / `W` 批量导出过滤结果 / `b` 导入 M3U（如 `--export-playlist` / `--import-playlist` / `--list-playlists` / `--search` / `--stats` 等一次性命令行选项见[命令行](#命令行--command-line)）、`P` 从头播放整单、`I`/`H` 整单追加到队尾 / 下一首播放、`J`/`K` 调整歌单顺序、`V` 反转歌单列表、`o` 按字段排序歌单列表、`S` 随机重排、`o` 按字段排序、`D` 去重（写回歌单）、移除与删除撤销（`u`，5 秒内）、内置收藏歌单 |
| 设置面板 | `,` 键配置音乐目录、p2chip 参数、语言、格式偏好、图标集、右面板模式与折叠状态、曲库排序与在线歌词开关，`Ctrl+R` 触发增量扫描 |
| 多播放模式 | 顺序 / 循环 / 单曲 / 随机 |
| 睡眠定时 | `t` 在 15 / 30 / 60 分钟与关闭之间循环，`T` 取消；状态栏显示剩余分钟倒计时，到期自动暂停并保留播放位置 |
| 状态反馈 | 音量、播放模式、Lo-Fi、歌词偏移与快进快退在状态栏显示本地化瞬态提示（2 秒自动清除） |

---

## 依赖 / Dependencies

### 系统依赖

```bash
# macOS — 必须
xcode-select --install   # 提供 clang（CGO 需要）
brew install ffmpeg      # 8-bit 模式的音频处理

# 8-bit 模式（可选，不使用时无需安装）
pip install p2chip onnxruntime 'scipy<1.12'
brew install fluidsynth
```

> **Linux**：需要 ALSA 开发库 (`libasound2-dev` / `alsa-lib-devel`) 以及 GCC。

### Go 依赖（自动管理）

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — TUI 框架
- [Beep v2](https://github.com/gopxl/beep) — 音频播放
- [dhowden/tag](https://github.com/dhowden/tag) — 音频标签读取
- [id3v2](https://github.com/bogem/id3v2) — 读取内嵌 USLT 歌词
- [go-sqlite3](https://github.com/mattn/go-sqlite3) — SQLite（**需要 CGO**）

---

## 安装 / Installation

```bash
git clone https://github.com/lonsty/music-tui
cd music-tui

# 本地编译（CGO 必须启用）
CGO_ENABLED=1 go build -o music-tui ./cmd/music-tui

./music-tui ~/Music   # 首次运行指定目录
./music-tui           # 后续直接运行，目录从数据库读取
./music-tui --version # 查看版本
./music-tui --help    # 查看用法
```

`--version` / `-v` 输出版本号（本地默认构建显示 `dev`，`build.sh` 与正式发布注入 tag 版本号）后退出；`--help` / `-h` 输出用法后退出。

### 交叉编译 / Cross-compilation

使用 `build.sh`（需要 [zig](https://ziglang.org/)）：

```bash
brew install zig        # macOS 上安装 zig
chmod +x build.sh
./build.sh              # macOS 上：构建 macOS arm64/amd64 + Windows
                        # Linux 上：构建 Linux arm64/amd64 + Windows
```

> **Linux 目标**必须在 Linux 主机上构建（oto/v3 用 `pkg-config alsa` 查找 ALSA 头文件，macOS 上不存在）。  
> Linux 上需要先安装：`sudo apt install libasound2-dev`

也可以通过打 tag 触发 GitHub Actions 自动构建所有平台：

```bash
git tag v1.0.0 && git push origin v1.0.0
```

输出文件 (`bin/`)：

| 文件 | 平台 | 构建主机 |
|------|------|---------|
| `music-tui-darwin-arm64` | macOS Apple Silicon | macOS |
| `music-tui-darwin-amd64` | macOS Intel | macOS |
| `music-tui-linux-amd64` | Linux x86_64 | Linux |
| `music-tui-linux-arm64` | Linux ARM64 | Linux |
| `music-tui-windows-amd64.exe` | Windows x86_64 | macOS 或 Linux |

> **Linux 运行依赖**：`libasound2`（ALSA，桌面 Linux 均预装）和 glibc。  
> **Windows / macOS**：无额外运行时依赖。

---

## 快速上手 / Quick Start

首次启动会自动扫描音乐目录：

1. 默认扫描 `~/Music`；如需更换，按 `,` 打开设置面板
2. 在 **Directory** 栏填入音乐目录，按 `Enter` 保存
3. 任意主视图按 `Ctrl+R` 可随时增量重新扫描
4. 扫描在后台进行，完成后列表自动刷新；期间仍可操作

---

## 快捷键 / Keyboard Shortcuts

<!-- BEGIN GENERATED KEYS -->

### 全局 / Global

| 键 | 功能 |
|----|------|
| `Esc` | 取消 / 关闭 |
| `Ctrl+C` | 立即退出 |
| `q` | 退出 |
| `Space` | 暂停 / 继续 |
| `n` | 下一首 |
| `p` | 上一首 |
| `<` | 快退 5 秒 |
| `>` | 快进 5 秒 |
| `+ / =` | 音量增大 |
| `-` | 音量减小 |
| `m` | 切换播放模式 |
| `M` | 静音 / 取消静音 |
| `b` | 切换 8-bit 音效（转换 + 淡入淡出） |
| `r` | Lo-Fi 降档（降低采样率） |
| `R` | Lo-Fi 升档（提升采样率） |
| `F7` | 播放 / 暂停（媒体键映射） |
| `t` | 切换睡眠定时 |
| `F8` | 停止（媒体键映射） |
| `T` | 取消睡眠定时 |
| `F9` | 下一首（媒体键映射） |
| `F6` | 上一首（媒体键映射） |
| `F11` | 音量减小（媒体键映射） |
| `F12` | 音量增大（媒体键映射） |
| `4` | 打开播放队列 |
| `6` | 最常播放 |
| `f` | 切换全屏 |
| `5` | 打开最近播放 |
| `l` | 切换歌词 / 播放器面板 |
| `\` | 折叠 / 展开右侧面板 |
| `Tab` | 切换标签页 |
| `?` | 显示此帮助 |
| `Ctrl+R` | 重新加载曲库 |

### 普通模式 / Normal

| 键 | 功能 |
|----|------|
| `Esc` | 清除搜索筛选 |
| `Enter` | 播放选中曲目 |
| `/` | 搜索（s: 艺术家  a: 专辑  t: 标题  f: 格式  g: 流派  y: 年份） |
| `a` | 加入歌单 |
| `i` | 曲目信息 |
| `1` | 显示曲目视图 |
| `2` | 显示专辑视图 |
| `3` | 显示艺术家视图 |
| `o` | 切换曲库排序方式 |
| `,` | 设置（音乐目录 · p2chip 选项） |
| `j / ↓` | 向下移动 |
| `k / ↑` | 向上移动 |
| `g` | 跳到顶部 |
| `G` | 跳到底部 |
| `PgDn / Ctrl+D` | 向下翻页 |
| `PgUp / Ctrl+U` | 向上翻页 |
| `c` | 跳到正在播放 |
| `[` | 歌词提前 0.5 秒 |
| `]` | 歌词延后 0.5 秒 |
| `L` | 收藏 / 取消收藏 |
| `e` | 加入队列末尾 |
| `E` | 插到下一首播放 |

### 分组视图 / Groups

| 键 | 功能 |
|----|------|
| `Esc` | 返回 |
| `Enter` | 打开分组 |
| `P` | 播放整组 |
| `j / ↓` | 向下移动 |
| `k / ↑` | 向上移动 |
| `g` | 跳到顶部 |
| `G` | 跳到底部 |
| `PgDn / Ctrl+D` | 向下翻页 |
| `PgUp / Ctrl+U` | 向上翻页 |
| `c` | 跳到正在播放 |
| `/` | 搜索（s: 艺术家  a: 专辑  t: 标题  f: 格式  g: 流派  y: 年份） |
| `a` | 整组加入歌单 |
| `i` | 曲目信息 |
| `L` | 收藏 / 取消收藏 |
| `I` | 整组追加到队列 |
| `H` | 下一首播放整组 |
| `1` | 显示曲目视图 |
| `2` | 显示专辑视图 |
| `3` | 显示艺术家视图 |
| `o` | 切换曲库排序方式 |
| `,` | 设置（音乐目录 · p2chip 选项） |

### 歌单列表 / Playlists

| 键 | 功能 |
|----|------|
| `Esc` | 清除搜索筛选 |
| `Enter` | 打开歌单 |
| `P` | 从头播放歌单 |
| `j / ↓` | 向下移动 |
| `k / ↑` | 向上移动 |
| `g` | 跳到顶部 |
| `G` | 跳到底部 |
| `PgDn / Ctrl+D` | 向下翻页 |
| `PgUp / Ctrl+U` | 向上翻页 |
| `/` | 搜索（s: 艺术家  a: 专辑  t: 标题  f: 格式  g: 流派  y: 年份） |
| `N` | 新建歌单 |
| `F2` | 重命名歌单 |
| `d` | 删除歌单 |
| `I` | 歌单追加到队列 |
| `H` | 下一首播放整个歌单 |
| `u` | 撤销删除或移动（5 秒内） |
| `J` | 歌单下移一位 |
| `K` | 歌单上移一位 |
| `V` | 反转歌单顺序 |
| `y` | 复制歌单 |
| `o` | 排序歌单列表 |
| `w` | 导出歌单为 M3U |
| `W` | 导出过滤后的歌单为 M3U |
| `b` | 从 M3U 导入歌单 |
| `,` | 设置（音乐目录 · p2chip 选项） |

### 歌单曲目 / Playlist tracks

| 键 | 功能 |
|----|------|
| `Esc` | 返回歌单列表 |
| `Enter` | 播放选中曲目 |
| `/` | 搜索（s: 艺术家  a: 专辑  t: 标题  f: 格式  g: 流派  y: 年份） |
| `i` | 曲目信息 |
| `a` | 添加或移除曲目 |
| `x` | 移除曲目 |
| `u` | 撤销移除或重排（5 秒内） |
| `J` | 曲目下移一位 |
| `K` | 曲目上移一位 |
| `S` | 随机重排歌单 |
| `o` | 排序歌单曲目 |
| `D` | 移除重复歌单曲目 |
| `V` | 反转歌单 |
| `,` | 设置（音乐目录 · p2chip 选项） |
| `j / ↓` | 向下移动 |
| `k / ↑` | 向上移动 |
| `g` | 跳到顶部 |
| `G` | 跳到底部 |
| `PgDn / Ctrl+D` | 向下翻页 |
| `PgUp / Ctrl+U` | 向上翻页 |
| `c` | 跳到正在播放 |
| `[` | 歌词提前 0.5 秒 |
| `]` | 歌词延后 0.5 秒 |
| `L` | 收藏 / 取消收藏 |
| `e` | 加入队列末尾 |
| `E` | 插到下一首播放 |

### 全屏 / Fullscreen

| 键 | 功能 |
|----|------|
| `Esc / f` | 切换全屏 |
| `Enter` | 定位到选中歌词行 |
| `↑ / k` | 向上浏览歌词 |
| `↓ / j` | 向下浏览歌词 |
| `[ / ,` | 歌词提前 0.5 秒 |
| `] / .` | 歌词延后 0.5 秒 |

### 队列浮层 / Queue

| 键 | 功能 |
|----|------|
| `Esc` | 清除搜索筛选 |
| `Enter` | 播放队列选中的曲目 |
| `j / ↓` | 向下移动 |
| `k / ↑` | 向上移动 |
| `g` | 跳到顶部 |
| `G` | 跳到底部 |
| `PgDn / Ctrl+D` | 向下翻页 |
| `PgUp / Ctrl+U` | 向上翻页 |
| `c` | 跳到正在播放 |
| `/` | 搜索（s: 艺术家  a: 专辑  t: 标题  f: 格式  g: 流派  y: 年份） |
| `a` | 加入歌单 |
| `i` | 曲目信息 |
| `L` | 收藏 / 取消收藏 |
| `x` | 移除曲目 |
| `C` | 清空播放队列 |
| `u` | 撤销入队、清空、移除、移动、重排、排序或去重（5 秒内） |
| `D` | 移除重复队列条目 |
| `J` | 曲目下移一位 |
| `X` | 移除缺失队列条目 |
| `V` | 反转队列 |
| `s` | 队列保存为歌单 |
| `S` | 随机重排队列 |
| `o` | 排序队列 |
| `K` | 曲目上移一位 |

### 最近播放 / Recent

| 键 | 功能 |
|----|------|
| `Esc` | 清除搜索筛选 |
| `Enter` | 播放选中曲目 |
| `j / ↓` | 向下移动 |
| `k / ↑` | 向上移动 |
| `g` | 跳到顶部 |
| `G` | 跳到底部 |
| `PgDn / Ctrl+D` | 向下翻页 |
| `PgUp / Ctrl+U` | 向上翻页 |
| `c` | 跳到正在播放 |
| `/` | 搜索（s: 艺术家  a: 专辑  t: 标题  f: 格式  g: 流派  y: 年份） |
| `a` | 加入歌单 |
| `i` | 曲目信息 |
| `L` | 收藏 / 取消收藏 |
| `e` | 加入队列末尾 |
| `E` | 插到下一首播放 |
| `C` | 清空历史 |
| `x` | 从历史中移除 |
| `u` | 撤销清空 / 移除（5 秒内） |
| `o` | 排序最近播放 |

### 最常播放 / Top played

| 键 | 功能 |
|----|------|
| `Esc` | 清除搜索筛选 |
| `Enter` | 播放选中的最常播放曲目 |
| `j / ↓` | 向下移动 |
| `k / ↑` | 向上移动 |
| `g` | 跳到顶部 |
| `G` | 跳到底部 |
| `PgDn / Ctrl+D` | 向下翻页 |
| `PgUp / Ctrl+U` | 向上翻页 |
| `c` | 跳到正在播放 |
| `/` | 搜索（s: 艺术家  a: 专辑  t: 标题  f: 格式  g: 流派  y: 年份） |
| `a` | 加入歌单 |
| `i` | 曲目信息 |
| `L` | 收藏 / 取消收藏 |
| `e` | 加入队列末尾 |
| `E` | 插到下一首播放 |
| `C` | 清空播放统计 |
| `x` | 移除曲目播放统计 |
| `u` | 撤销清空 / 移除统计（5 秒内） |
| `o` | 排序最常播放 |

### 设置浏览 / Settings browse

| 键 | 功能 |
|----|------|
| `Esc` | 关闭 |
| `Enter` | 编辑字段 / 切换取值 |
| `↑ / k` | 向上滚动 |
| `↓ / j` | 向下滚动 |
| `Ctrl+R` | 重新加载曲库 |

### 设置编辑 / Settings edit

| 键 | 功能 |
|----|------|
| `Esc` | 取消 / 关闭 |
| `Enter` | 保存 |
| `Ctrl+R` | 重新加载曲库 |

<!-- END GENERATED KEYS -->

在“加入歌单”浮层中按 `N` 可直接新建歌单并加入当前曲目。

### 多媒体键映射 / Media Key Mapping

终端程序无法直接接收系统媒体键（⏯ ⏭ ⏮）。music-tui 的做法是：将以下 F 键定义为"媒体键接收端"，由用户通过系统工具把媒体键重映射为对应的 F 键，按下媒体键时系统实际发出的是 F 键事件，终端转发给 music-tui。

| F 键 | 功能 |
|------|------|
| `F6` | 上一曲 |
| `F7` | 播放 / 暂停 |
| `F8` | 停止 |
| `F9` | 下一曲 |
| `F11` | 音量减 |
| `F12` | 音量加 |

#### macOS — Karabiner-Elements（推荐）

[Karabiner-Elements](https://karabiner-elements.pqrs.org/) 是 macOS 上最可靠的按键重映射工具，无需命令行配置。

**方式一：图形界面（Simple Modifications）**

1. 打开 Karabiner-Elements → **Simple Modifications** 标签
2. 选择目标键盘，点击 **Add item**，添加以下映射：

| From（按下的键） | To（发送的键） |
|----------------|--------------|
| `rewind` | `f6` |
| `play_or_pause` | `f7` |
| `fastforward` | `f9` |
| `volume_decrement` | `f11` |
| `volume_increment` | `f12` |

**方式二：JSON 配置文件**

将以下内容保存为 `~/.config/karabiner/assets/complex_modifications/music-tui.json`，然后在 Karabiner-Elements → **Complex Modifications** → **Add rule** 中启用：

```json
{
  "title": "music-tui media keys",
  "rules": [
    {
      "description": "Map media keys to F6-F12 for music-tui",
      "manipulators": [
        {
          "type": "basic",
          "from": { "consumer_key_code": "rewind" },
          "to": [{ "key_code": "f6" }]
        },
        {
          "type": "basic",
          "from": { "consumer_key_code": "play_or_pause" },
          "to": [{ "key_code": "f7" }]
        },
        {
          "type": "basic",
          "from": { "consumer_key_code": "fastforward" },
          "to": [{ "key_code": "f9" }]
        },
        {
          "type": "basic",
          "from": { "consumer_key_code": "volume_decrement" },
          "to": [{ "key_code": "f11" }]
        },
        {
          "type": "basic",
          "from": { "consumer_key_code": "volume_increment" },
          "to": [{ "key_code": "f12" }]
        }
      ]
    }
  ]
}
```

> **注意**：此配置会将媒体键全局重映射为 F 键，macOS 系统自带的媒体控制（控制 Music.app 等）将不再响应。如需仅在终端聚焦时生效，可在 Complex Modifications 中为每条规则添加 `"conditions": [{"type": "frontmost_application_if", "bundle_identifiers": ["com.apple.Terminal", "com.googlecode.iterm2"]}]`。

#### macOS — skhd

[skhd](https://github.com/koekeishiya/skhd) 原生支持媒体键绑定，无需 Karabiner，更轻量。

```sh
brew install koekeishiya/formulae/skhd
skhd --install-service && skhd --start-service
```

**授权辅助功能**（必须，否则 skhd 无法监听按键）：

系统设置 → 隐私与安全 → 辅助功能 → 点击 `+` 添加 `/opt/homebrew/bin/skhd` → 开启开关

在 `~/.skhdrc`（或 `~/.config/skhd/skhdrc`）中添加：

```
play       : osascript -e 'tell application "System Events" to key code 96'   # F7 播放/暂停
previous   : osascript -e 'tell application "System Events" to key code 97'   # F6 上一曲
next       : osascript -e 'tell application "System Events" to key code 101'  # F9 下一曲
rewind     : osascript -e 'tell application "System Events" to key code 100'  # F8 停止
sound_down : osascript -e 'tell application "System Events" to key code 103'  # F11 音量减
sound_up   : osascript -e 'tell application "System Events" to key code 111'  # F12 音量加
```

重载配置：

```sh
skhd -r
```

> **注意**：skhd 拦截媒体键是全局生效的，系统其他应用（如 Music.app）将不再收到这些键。

#### Linux — xbindkeys + xdotool

```sh
# 安装工具
sudo apt install xbindkeys xdotool   # Debian/Ubuntu
sudo dnf install xbindkeys xdotool   # Fedora

# 生成默认配置
xbindkeys --defaults > ~/.xbindkeysrc
```

在 `~/.xbindkeysrc` 中追加：

```sh
# music-tui 媒体键映射
"xdotool key F7"
  XF86AudioPlay

"xdotool key F6"
  XF86AudioPrev

"xdotool key F9"
  XF86AudioNext

"xdotool key F8"
  XF86AudioStop

"xdotool key F11"
  XF86AudioLowerVolume

"xdotool key F12"
  XF86AudioRaiseVolume
```

```sh
# 重新加载配置（无需重启）
pkill xbindkeys; xbindkeys
```

> 提示：在主视图内用 `Space`/`n`/`p`/`+`/`-` 快捷键效果相同。浮层为模态，浮层内仍可用媒体 F 键、`Esc`、`?` 与 `Ctrl+R`。

## 命令行 / Command Line

`music-tui [music-dir]` 启动 TUI（首次启动指定音乐目录）并支持以下一次性命令行选项。

除直接启动 TUI 外，`music-tui` 还提供一次性命令行模式：打开本地数据库、完成一次读写后立即退出，不启动 TUI、不初始化音频。全部选项与完整说明以 `music-tui --help` 为准，下表按帮助输出的六个主题分组给出摘要。

- 一次性模式之间互斥：同时传入两个模式（如 `--history --top-played`、`--clear-queue --stats`）以退出码 2 退出并输出可读错误。
- 修饰旗标不属于模式：`--export-out <路径>` 配合 `--export-playlist` / `--search` / `--history` / `--top-played` 写出 M3U；`--absolute` 配合 M3U 导出模式写出绝对路径；`--query <查询>` 配合 `--export-playlist` / `--export-queue` / `--export-all-playlists` 筛选导出曲目，配合 `--history` / `--top-played` / `--scrobble-export`（含 JSON）过滤收听记录，配合 `--create-playlist` 按查询预置曲目，或配合 `--list-tracks[-json]` / `--queue-tracks[-json]` 过滤列表；`--sort-by-field <字段>` 配合 `--history` / `--history-json` / `--top-played` / `--top-played-json` 排序；`--sort-by <字段>` 配合 `--list-playlists[-json]`（字段为 `name` / `tracks` / `duration` / `added`）、`--list-lyrics-offsets[-json]`（字段为 `path` / `offset` / `id`）及 `--list-tracks[-json]` / `--search[-json]`（含 `--export-out` 导出）/ `--playlist-tracks[-json]` / `--queue-tracks[-json]` / `--export-playlist` / `--export-queue` / `--export-all-playlists` / `--sort-playlist` / `--sort-queue` 排序；`--limit <N>` 亦适用于 `--list-playlists[-json]`、 `--export-playlist` / `--export-queue` / `--export-all-playlists` 截断导出条数；`--query` 亦配合 `--export-all-playlists` 过滤每个歌单、`--export-queue` 过滤队列导出、`--queue-playlist[-next]` 过滤整单入队；`--dry-run` 配合清理、删除、排序、随机重排、复制、合并、改名、去重、队列入队 / 移动 / 反转 / 排序、歌单按路径或查询增删等写模式只打印 `Would ...` 预览而不改动数据。
- JSON 输出：`--*-json` 模式输出机器可读结果；数组无结果为 `[]`，对象无内容为 `{}`，时间为 UTC RFC3339 或 `null`，未知格式为 `Unknown`。字段契约见 `openspec/specs/cli-launcher/spec.md`。

**通用 / General**

| 选项 | 说明 |
|------|------|
| `-h`, `--help` | 按主题分组打印全部选项并退出 |
| `-v`, `--version` | 打印版本号并退出 |
| `--dry-run` | 预览任意受支持的写模式（清理 / 删除 / 排序 / 随机重排 / 复制 / 合并 / 改名 / 去重 / 队列变更 / 歌单曲目增删），只打印 `Would ...` 摘要，不改动数据；也适用于 M3U 导出模式（`--export-playlist` / `--export-queue` / `--export-all-playlists` / `--search`/`--list-tracks`/`--history`/`--top-played` 配合 `--export-out`），打印 `Would export N tracks to <路径>` 且不写文件 |
| `--paths` / `--paths-json` | 输出解析后的数据目录、数据库文件、封面 / 歌词缓存目录与音乐目录（文本 / JSON） |
| `--completion <shell>` | 输出 bash / zsh / fish 补全脚本（由当前全部选项生成） |

**曲库 / Library**

| 选项 | 说明 |
|------|------|
| `--sync [目录]` | 增量扫描并同步曲库，打印新增 / 更新 / 删除数量；`--dry-run` 只比较 mtime 并打印 `Would sync: A added, U updated, R removed` |
| `--sync-json [目录]` | 同上，输出 `{added, updated, deleted, error}` JSON |
| `--search <查询>` / `--search-json <查询>` | 按与 TUI 相同的搜索语义匹配曲库，打印 `艺术家<TAB>标题<TAB>路径` 与 `Matched N tracks` / JSON 数组；配合 `--export-out` 导出 M3U（支持 `--dry-run`）；可用 `--sort-by <字段>` 排序、`--limit <N>` 截断 |
| `--search-queue <查询>` | 把匹配曲目追加到持久化队列（跳过已排队 ID），打印 `Queued N tracks`；支持 `--dry-run`；可用 `--sort-by <字段>` 排序、`--limit <N>` 截断后再入队 |
| `--search-json <查询>` | 同上查询，输出 JSON 数组（含 `album` 字段） |
| `--track-info <路径>` | 打印单曲完整元数据（标签、格式、时长、大小、音频属性、统计、时间戳） |
| `--track-info-json <路径>` | 同上，输出单个 JSON 对象 |
| `--list-tracks` / `--list-tracks-json` | 按曲库默认顺序列出全部曲目（`艺术家<TAB>标题<TAB>路径` 加 `<N> tracks` / JSON 数组）；可用 `--query <查询>` 过滤、`--sort-by <字段>` 排序、`--limit <N>` 截断；`--list-tracks --export-out <路径>` 导出 M3U（支持 `--absolute` 与 `--dry-run`） |
| `--stats` | 打印曲库统计（曲目数、总时长、格式分布、歌单数、历史条数） |
| `--stats-json` | 同上，输出 JSON 对象 |
| `--missing-files` / `--missing-files-json` | 报告曲库中路径已不存在于磁盘的曲目（`艺术家<TAB>标题<TAB>路径` 加 `<N> missing files` / JSON 数组；可用 `--query <查询>` 过滤、`--sort-by <字段>` 排序、`--limit <N>` 截断），只读 |
| `--prune-missing` | 删除曲库中文件已不存在的曲目，并清理其歌单引用、播放历史、累计统计与歌词偏移（支持 `--dry-run` 预览） |
| `--duplicate-report` / `--duplicate-report-json` | 报告按 艺术家/专辑/标题 判定的重复曲目组（文本 / JSON；可用 `--query <查询>` 保留任一成员匹配的组、`--limit <N>` 按组数截断），只读 |

**歌单 / Playlists**

| 选项 | 说明 |
|------|------|
| `--export-playlist <名称>` | 导出歌单为 M3U（可用 `--export-out` 指定路径；`--query <查询>` 只导出匹配曲目，`--sort-by <字段>` 排序、`--limit <N>` 截断，`--absolute` 写绝对路径；支持 `--dry-run` 预览） |
| `--export-out <路径>` | `--export-playlist` / `--search` / `--history` / `--top-played` / `--list-tracks` 的输出路径 |
| `--absolute` | 配合 M3U 导出模式（`--export-playlist` / `--search`+`--export-out` / `--history` / `--top-played` / `--export-queue` / `--export-all-playlists`）把导出的曲目路径写成绝对路径，不改动数据库 |
| `--import-playlist <路径>` | 导入 M3U 为新歌单（`--import-name` 指定名称；支持 `--dry-run`） |
| `--import-name <名称>` | `--import-playlist` 的歌单名称 |
| `--list-playlists` / `--list-playlists-json` | 列出歌单及曲目数（文本 / JSON；可用 `--query <查询>` 按名称过滤、`--sort-by name|tracks|duration|added` 排序、`--limit <N>` 截断） |
| `--playlist-tracks <名称>` / `--playlist-tracks-json <名称>` | 列出歌单曲目（文本 / JSON，`favorites` 不区分大小写；可配合 `--query <查询>` 过滤、`--sort-by <字段>` 排序、`--limit <N>` 截断） |
| `--rename-playlist <旧名> --rename-to <新名>` | 重命名歌单（去除首尾空白；目标名已被占用或为保留名 `favorites` 时报错；支持 `--dry-run`） |
| `--delete-playlist <名称>` | 删除歌单（内置收藏不可删除；支持 `--dry-run`） |
| `--playlist-add <名称> --track <路径>…` / `--playlist-remove <名称> --track <路径>…` | 向歌单追加 / 从歌单移除曲目（支持 `--dry-run`） |
| `--playlist-add-search <名称> --query <查询>` / `--playlist-remove-search <名称> --query <查询>` | 按与 `--search` 相同的查询语义把匹配曲目加入 / 移出歌单（跳过已存在 / 未在歌单中的曲目；可用 `--sort-by <字段>` 排序、`--limit <N>` 截断；支持 `--dry-run`） |
| `--query <查询>` | 配合 `--export-playlist` / `--export-queue` / `--export-all-playlists` / `--playlist-tracks` / `--playlist-tracks-json` / `--list-tracks[-json]` / `--queue-tracks[-json]` 筛选输出曲目（队列与队列列表仅保留仍在曲库且匹配的条目），配合 `--playlist-add-search` / `--playlist-remove-search` 按查询增删，配合 `--queue-playlist[-next]` 按查询整单入队，或配合 `--create-playlist` 按查询预置新歌单曲目（与 `--track` 互斥） |
| `--sort-playlist <名称> --sort-by <字段>` | 按字段（`title`、`album`、`year`、`duration`、`format`、`added`、`artist_album`）重排并写回歌单（支持 `--dry-run`） |
| `--move-playlist <名称> --to-position <下标>` | 把歌单移动到 0 起始位置（越界夹紧；内置收藏不可移动；支持 `--dry-run`） |
| `--move-playlist-track <名称> --track <路径> --to-position <下标>` | 把歌单中指定曲目移动到 0 起始位置（越界夹紧；支持 `--dry-run`） |
| `--shuffle-playlist <名称>` | 随机重排歌单（支持 `--dry-run`） |
| `--reverse-playlist <名称>` | 反转歌单曲目顺序（支持 `--dry-run`） |
| `--copy-playlist <名称> [--copy-to <新名>]` | 复制歌单（支持 `--dry-run`） |
| `--merge-playlist <源> --into-playlist <目标>` | 把源歌单曲目追加到目标歌单（跳过重复；支持 `--dry-run`） |
| `--playlist-diff <源> --against-playlist <目标>` | 比较两个歌单：默认列出仅源歌单有的曲目，`--common` 列出交集，`--only-in-target` 列出仅目标歌单有的曲目（可用 `--query <查询>` 过滤、`--sort-by <字段>` 排序、`--limit <N>` 截断） |
| `--playlist-diff-json <源> --against-playlist <目标>` | 同 `--playlist-diff`，输出 JSON 对象（`source` / `target` / `mode` / `count` / `tracks`；支持 `--query` / `--sort-by` / `--limit`） |
| `--export-all-playlists [--export-dir <目录>]` | 批量导出全部歌单到目录（不覆盖已有文件；可配合 `--query <查询>` 过滤、`--sort-by <字段>` 排序、`--limit <N>` 截断每个歌单；支持 `--dry-run` 预览） |
| `--import-all-playlists <目录>` | 批量导入目录内全部 M3U 为新歌单（支持 `--dry-run`） |
| `--dedupe-playlist <名称>` / `--dedupe-all-playlists` | 去除单个 / 全部歌单重复曲目（支持 `--dry-run`） |
| `--create-playlist <名称> [--track <路径>…] [--query <查询>]` | 新建歌单（给出 `--track` 时按参数顺序、或给出 `--query` 时按曲库默认顺序匹配的曲目预置新歌单并输出 `Created playlist <名称> (<N> tracks)`；`--query` 模式可用 `--sort-by <字段>` 排序、`--limit <N>` 截断，`--track` 模式不受影响；`--track` 与 `--query` 互斥；支持 `--dry-run`） |
| `--save-queue-playlist <名称>` | 把持久化队列保存为新歌单（支持 `--dry-run`） |

**播放队列 / Play queue**

| 选项 | 说明 |
|------|------|
| `--queue <路径>` | 向持久化队列追加曲目（可重复；支持 `--dry-run`） |
| `--queue-next <路径>` | 把曲目插入持久化队列头部（可重复，跳过已排队 ID；支持 `--dry-run`） |
| `--import-queue-next <路径>` | 把 M3U 曲目插入持久化队列头部（跳过已排队 ID 与未知路径；支持 `--dry-run`） |
| `--import-queue <路径>` | 把 M3U 曲目追加到持久化队列（支持 `--dry-run`） |
| `--export-queue <路径>` | 把持久化队列导出为 M3U（支持 `--absolute`；`--query <查询>` 只导出仍在曲库且匹配的曲目，`--sort-by <字段>` 只重排库内条目，`--limit <N>` 截断写出条数；支持 `--dry-run` 预览） |
| `--queue-tracks` / `--queue-json` | 查看持久化队列（文本 / JSON，含缺失条目标记；可用 `--query <查询>` 过滤、`--sort-by <字段>` 排序库内条目（缺失条目保持原位，同 `--sort-queue`）、`--limit <N>` 截断） |
| `--queue-remove <路径>` | 从队列移除指定路径（可重复；支持 `--dry-run`） |
| `--queue-prune` | 移除队列中已不在曲库的条目（支持 `--dry-run`） |
| `--queue-move <路径> --to-index <下标>` | 移动队列曲目到 0 起始下标（越界自动收敛；支持 `--dry-run`） |
| `--queue-reverse` | 反转队列顺序（支持 `--dry-run`） |
| `--shuffle-queue` | 随机重排持久化队列（含缺失条目，Fisher-Yates；支持 `--dry-run`） |
| `--dedupe-queue` | 移除持久化队列中的重复条目（保留首次出现顺序，含悬空 ID；支持 `--dry-run`） |
| `--queue-playlist <名称>` | 把歌单曲目按顺序追加到队列末尾，跳过已在队列的曲目（支持 `--dry-run`；可配合 `--query <查询>` 只入队匹配曲目，`--sort-by <字段>` 排序、`--limit <N>` 截断） |
| `--queue-playlist-next <名称>` | 把歌单曲目中尚未入队的曲目按顺序插入队头（下一批播放；支持 `--dry-run`；可配合 `--query <查询>` 只入队匹配曲目，`--sort-by <字段>` 排序、`--limit <N>` 截断） |
| `--sort-queue --sort-by <字段>` | 按字段（`title`、`album`、`year`、`duration`、`format`、`added`、`artist_album`）稳定排序队列中仍在曲库的条目，缺失条目保持原位置（支持 `--dry-run`） |
| `--clear-queue` | 清空持久化队列 |

**历史与统计 / History & stats**

| 选项 | 说明 |
|------|------|
| `--history` / `--history-json` | 最近播放（默认最新在前；文本 / JSON；可配合 `--export-out`；`--query <查询>` 过滤、`--sort-by-field` 排序、`--limit` 截断；`--export-out` 配合 `--dry-run` 预览） |
| `--top-played` / `--top-played-json` | 最常播放（默认播放次数降序；文本 / JSON；可配合 `--export-out`；`--query <查询>` 过滤、`--sort-by-field` 排序、`--limit` 截断；`--export-out` 配合 `--dry-run` 预览） |
| `--sort-by-field <字段>` | 对最近播放 / 最常播放按 `title`、`artist`、`album`、`format`、`year`、`duration` 稳定排序 |
| `--limit <N>` | 仅输出 `--history` / `--top-played` 排序后，或 `--list-tracks[-json]` / `--search[-json]` / `--queue-tracks` / `--queue-json` / `--playlist-tracks[-json]` / `--export-playlist` / `--export-queue` / `--export-all-playlists` 过滤排序后的前 N 条（摘要计数与导出随截断结果） |
| `--remove-history <路径>…` | 从最近播放历史移除指定曲目（可重复；未知或不在历史中静默跳过；支持 `--dry-run`） |
| `--remove-stats <路径>…` | 从累计播放统计移除指定曲目（可重复；未知或无统计静默跳过；不改播放历史；支持 `--dry-run`） |
| `--clear-history` / `--clear-stats` | 清空最近播放历史 / 累计播放统计 |
| `--session` / `--session-json` | 输出已保存的播放会话（上次曲目、位置、音量、播放模式、Lo-fi、队列条数；文本 / JSON），只读 |
| `--scrobble-export` / `--scrobble-export-json` | 按播放时间从旧到新导出播放历史为 `艺术家<TAB>标题<TAB>专辑<TAB>时间` 记录（文本 / JSON），可配合 `--query <查询>` 过滤与 `--limit <N>` 截断，只读 |

**设置与数据 / Settings & data**

| 选项 | 说明 |
|------|------|
| `--lyrics-offset <路径> --offset-ms <毫秒>` | 设置单曲歌词偏移（±30000 毫秒；支持 `--dry-run`） |
| `--lyrics-export <路径>` / `--lyrics-export-json <路径>` | 导出曲目的本地歌词（同目录 `.lrc` / `Lyrics/` / `lyrics/` / `.srt` / 内嵌 USLT；同步歌词带 `[MM:SS.CC]` 前缀，末尾 `<N> lines` / JSON 对象），只读 |
| `--list-lyrics-offsets` / `--list-lyrics-offsets-json` | 列出已保存歌词偏移（文本 / JSON，JSON 保留孤立键；可用 `--query <查询>` 按路径或 ID 过滤、`--sort-by path|offset|id` 排序、`--limit <N>` 截断，文本模式先跳过孤立键再截断） |
| `--clear-lyrics-offsets` / `--clear-lyrics-cache` | 清除全部歌词偏移 / 在线歌词缓存 |
| `--cover-cache-info` | 打印封面缓存文件数与总大小 |
| `--clear-cover-cache` | 清空封面缓存文件（支持 `--dry-run` 预览） |
| `--get-setting <键>` / `--set-setting <键>=<值>` | 读取单个设置项 / 写入设置项（可重复；`--set-setting` 支持 `--dry-run`） |
| `--list-settings` / `--list-settings-json` | 列出全部设置（`key<TAB>value` / JSON 对象；可用 `--query <查询>` 按键或值过滤、`--sort-by key|value` 排序、`--limit <N>` 截断） |
| `--unset-setting <键>…` | 删除设置项（可重复） |
| `--export-backup <路径>` / `--import-backup <路径>` | 导出一致性数据库快照 / 校验后整体恢复数据库（均支持 `--dry-run` 预览） |
| `--check-db` / `--check-db-json` | 运行 SQLite 完整性检查并输出摘要（文本 / JSON），损坏时退出 1 |

---

## 数据存储 / Data Storage

| 路径 | 内容 |
|------|------|
| `~/.local/share/music-tui/music-tui.db` | SQLite 数据库：曲库、配置、会话状态（含恢复用的播放队列 `queue_ids`） |
| `~/.cache/music-tui/covers/` | 封面图缓存（按文件路径 SHA256 命名） |
| `~/.cache/music-tui/lyrics/` | 在线歌词缓存（30 天有效） |
| `$TMPDIR/music-tui-*/` | 8-bit 转换临时文件（退出时自动清理） |

XDG 环境变量 `XDG_DATA_HOME` / `XDG_CACHE_HOME` 受支持。

---

## 歌词 / Lyrics

播放当前曲目时会自动加载歌词，来源顺序：

1. 音频同目录的 `<文件名>.lrc`、`Lyrics/<文件名>.lrc`、`lyrics/<文件名>.lrc` 或 `<文件名>.srt`
2. 内嵌 USLT 歌词标签
3. 在线歌词（lrclib.net），结果缓存到 `~/.cache/music-tui/lyrics/`，有效期 30 天；无歌词的空结果同样缓存；可在设置面板「在线歌词 / Online lyrics」字段关闭（设置键 `lyrics_online=0`，关闭后只查本地 `.lrc`，不读取缓存也不发起在线请求）

同步歌词按时间轴逐行高亮；纯文本歌词静态显示，不参与偏移。

- 列表视图：`[` 歌词提前 0.5 秒，`]` 歌词延后 0.5 秒（范围 ±30 秒，按曲目持久化）；存在同步歌词且偏移不为 0 时，状态栏与全屏歌词标题常驻显示偏移徽标（如 `+1.5s`）
- 全屏歌词视图（`f`）：`↑/k`、`↓/j` 手动浏览，`Enter` 跳转到选中歌词行，`,` 与 `.` 为偏移等效键；手动浏览后约 5 秒自动恢复跟随播放
- `l` 切换右侧面板的播放器 / 歌词模式，`\` 折叠右侧面板

网络失败或超时按无歌词处理，不影响播放；切歌会取消上一笔未完成的在线请求。

想查看已保存的按曲目歌词偏移可运行 `music-tui --list-lyrics-offsets`（每行 `路径<TAB>毫秒<TAB>+1.5s`）或 `--list-lyrics-offsets-json`（孤立键保留 `path: null`）。

想强制重新拉取在线歌词可运行 `music-tui --clear-lyrics-cache` 清空本地歌词缓存（默认 `~/.cache/music-tui/lyrics/`，遵循 `XDG_CACHE_HOME`），打印 `Cleared N lyrics cache entries`。

---

## 8-bit 芯片模式 / 8-bit Mode

按 `b` 键时：

1. 状态栏显示 **8-bit Converting…**
2. 后台调用 `p2chip` 将当前曲目转换为芯片音乐风格 MP3（约 10–60 秒）
3. 转换完成后 1.2 秒淡出原曲、淡入 8-bit 版本，自动跳转到相同时间点
4. 状态栏显示 **8-bit**

再次按 `b` 淡出切回原曲。已转换文件缓存在临时目录，同一曲目再次按 `b` 无需重新转换。

切歌时若处于 8-bit 模式，新曲目自动触发转换。

**p2chip 参数**（设置面板 Options 栏）示例：

```
--sf2 nes --onset 0.6 --trim 0:60
--sf2 gameboy --min-note 200
```

---

## Lo-Fi 模式 / Lo-Fi Mode

`r` 键降低虚拟采样率（效果更重），`R` 键升高（效果减弱）。共 7 档（含关闭）：

| 档位 | 虚拟采样率 | 状态栏 |
|------|-----------|--------|
| 0 | off | — |
| 1 | 11.0 kHz | `11.0k` |
| 2 | 5.5 kHz | `5.5k` |
| 3 | 2.8 kHz | `2.8k` |
| 4 | 1.4 kHz | `1.4k` |
| 5 | 689 Hz | `689` |
| 6 | 344 Hz | `344` |

IIR 低通滤波器防止混叠，保持干净的降采样质感（无噪声）。

---

## 开发 / Development

构建门禁、依赖环境与提交流程见 [CONTRIBUTING.md](./CONTRIBUTING.md)；架构边界见 [ARCHITECTURE.md](./ARCHITECTURE.md)；行为规格见 `openspec/specs/`。

真实音频播放测试默认跳过；设置环境变量 `MUSIC_TUI_TEST_MP3=/path/to/track.mp3` 后运行 `go test ./internal/audio/...` 可启用。

---

## 许可证 / License

MIT，详见 [LICENSE](./LICENSE)。
