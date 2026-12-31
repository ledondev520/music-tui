# Design: 同目录封面文件兜底

## 查找时机与位置

在 `parseTrack` 读取标签之后、返回 `Track` 之前：若内嵌封面 `coverArt` 为空，则调用 `findSidecarCover(path)` 读取同目录候选文件字节填入 `CoverArt`。`ParseTrackWithCover` 已把任意 `CoverArt` 写入缓存并设置 `CoverPath`，无需改动缓存逻辑。

## 优先级与确定性

用 `os.ReadDir` 一次列出目录（返回结果已按文件名排序），把文件名转小写后与固定优先级表比对，取优先级最高者。同名不同大小写（如 `Cover.JPG`）视为同一候选。读取失败或目录不可读时返回 nil，不产生解析错误。

## 取舍

- 不递归上级目录：避免一张父目录图片误配给大量无关曲目，行为与 MPD 的目录级约定一致。
- 不限制图片格式内容：渲染层 `renderCoverArt` 已对不可解码数据优雅降级为占位图。
