# Proposal: 同目录封面文件兜底

## Why

许多下载或自压制的曲库并不在每个音频文件里嵌入封面，而是把 `cover.jpg` / `folder.png` 放在专辑目录里。成熟播放器（mpv、foobar2000、MPD 客户端）都会在缺少内嵌封面时回退到同目录封面文件。本应用目前只读取内嵌图片，这类曲库在界面中只显示占位图。

## What Changes

- 扫描曲目时若没有内嵌封面，SHALL 尝试读取音频文件所在目录中的封面图片作为封面。
- 候选文件名（大小写不敏感）按优先级：`cover.jpg`、`cover.jpeg`、`cover.png`、`folder.jpg`、`folder.jpeg`、`folder.png`、`front.jpg`、`front.jpeg`、`front.png`。
- 找到的封面与内嵌封面走同一缓存写入流程；内嵌封面始终优先。
- 只查看音频文件所在目录，不向上级目录查找。

## Capabilities

- `library-ingestion`: 封面缓存来源扩展。

## Impact

- 受影响代码：`internal/library/scanner.go`、`internal/library/library_test.go`、`README.md`。
- 不改变数据库结构；缓存复用现有封面缓存路径。

## Non-Goals

- 不解析 `cover` 以外的任意图片文件名。
- 不向上级目录递归查找。
