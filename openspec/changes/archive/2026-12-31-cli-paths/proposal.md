# Proposal: 命令行输出应用数据路径

## Why

脚本、备份工具与故障排查需要知道 `music-tui` 实际使用的数据目录、数据库文件、封面缓存与歌词缓存位置（受 `XDG_DATA_HOME` / `XDG_CACHE_HOME` 影响）。目前只能从 README 的默认表格推断，无法从程序本身查询。成熟 CLI（`git rev-parse --git-dir`、`npm config get cache`、`docker context inspect`）都提供打印解析后路径的命令。

## What Changes

- 新增 `--paths`（文本）：逐行打印 `data_dir<TAB><路径>`、`db_path<TAB><路径>`、`cover_cache_dir<TAB><路径>`、`lyrics_cache_dir<TAB><路径>`、`music_dir<TAB><路径或空>`（来自设置的音乐目录，未设置打印空值），退出 0。
- 新增 `--paths-json`：输出一个 JSON 对象，键为 `data_dir`、`db_path`、`cover_cache_dir`、`lyrics_cache_dir`、`music_dir`（未设置为空字符串），退出 0。
- 两者与其他一次性模式互斥（退出 2）；只读，不启动 TUI、不初始化音频。

## Capabilities

- `cli-launcher`: 新增数据路径输出命令行要求。

## Impact

- 受影响代码：`cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`。

## Non-Goals

- 不输出 8-bit 转换临时目录（进程级临时路径）。
- 不创建除 DataDir/CoverCacheDir/LyricsCacheDir 既有行为外的额外目录。
