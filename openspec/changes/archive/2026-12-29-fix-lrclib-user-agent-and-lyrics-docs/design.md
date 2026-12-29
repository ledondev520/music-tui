# Design

- User-Agent 不含版本号：软件版本在 `--version` 输出；在线请求只需标识客户端与仓库地址。
- `lrcLibBaseURL` 改为 `var` 但保持默认值 `https://lrclib.net/api`，测试通过 `t.Cleanup` 恢复；不改生产行为。
- README 只补充用户可见行为，链接到快捷键生成表，不重复键位字面量。
