# Proposal: 补齐零覆盖率导出辅助函数的测试并锁定 README 命令行清单

## Why

覆盖率报告显示若干被生产代码调用、规格有要求的函数覆盖率为 0%：`library.ContainsFold`（ASCII 无分配搜索折叠）、`library.TrackMatchesQuery`（字段前缀搜索）、`lyrics.PlainTextToLines`（纯文本歌词降级）、`store.GetPlaylistByName`、`tui.ValidateKeyRegistry`（启动校验入口）与 `Marquee.RenderCentered`（居中/滚动窗口渲染）。任何回归都没有测试拦截。此外 README「命令行」小节与 `--help` 的旗标清单目前靠人工同步（CONTRIBUTING 已要求同步，但无自动检查），容易漂移。

## What Changes

- `internal/library/search_test.go`：新增 `TestContainsFold`（ASCII 大小写、非 ASCII、空查询、缺失）与 `TestTrackMatchesQuery`（`s:` / `a:` / `t:` / `f:` / `g:` / `y:` 前缀及默认全字段）。
- `internal/lyrics/lrc_test.go`：新增 `TestPlainTextToLines`（CRLF、空行丢弃、前后空白裁剪）。
- `internal/store/playlist_test.go`：新增 `TestGetPlaylistByName`（存在返回、大小写敏感、不存在报错）。
- `internal/tui/keymap_test.go`：新增 `TestValidateKeyRegistryExported`（默认注册表校验返回 nil）。
- `internal/tui/marquee_test.go`（或现有测试文件）：新增 `TestMarqueeRenderCentered`（宽度 ≤0 返回空、文本短于宽度居中且宽度精确、溢出返回宽度列滚动窗口、CJK 宽字符宽度计算）。
- `cmd/music-tui/main_test.go`：新增 `TestReadmeCommandLineFlagsMatchHelp`：读取仓库 `README.md` 的「命令行 / Command Line」小节，提取 ``` --flag ``` 与 `--help` 输出（通过 `parseArgsFull([]string{"--help"})` 捕获）对比，双向缺失均报错。
- 无行为变化；`skip_specs: true`。

## Capabilities

无行为变化：仅新增测试。

## Impact

- 仅测试文件（可能新增 `internal/tui/marquee_render_centered_test.go`）。

## Non-Goals

- 不修改实现。
- 不自动生成 README 命令行表。
